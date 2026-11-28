package playlist

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const youtubeOrigin = "https://www.youtube.com"

type RemotePlaylist struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Privacy string `json:"privacy"`
	ContainsVideo bool `json:"containsVideo"`
	params string
}
type RemotePlaylists struct {
	Account string `json:"account"`
	AccountIndex string `json:"accountIndex"`
	Playlists []RemotePlaylist `json:"playlists"`
}
type RemoteCopyResult struct {
	Total int `json:"total"`
	Added int `json:"added"`
	Skipped int `json:"skipped"`
	Remaining int `json:"remaining"`
	Error string `json:"error,omitempty"`
}
type RemoteSession struct {
	http *http.Client
	version, visitor, accountIndex, delegated string
}

func loadYouTubeCookies(path string, now time.Time) (*cookiejar.Jar, error) {
	file, err := os.Open(path)
	if err != nil { return nil, errors.New("cookies.txt 파일을 읽을 수 없습니다") }
	defer file.Close()
	jar, _ := cookiejar.New(nil)
	scanner := bufio.NewScanner(io.LimitReader(file, 20*1024*1024))
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimPrefix(scanner.Text(), "#HttpOnly_")
		if strings.HasPrefix(line, "#") || strings.TrimSpace(line) == "" { continue }
		p := strings.SplitN(line, "\t", 7)
		if len(p) != 7 { continue }
		domain := strings.ToLower(strings.TrimPrefix(p[0], "."))
		// Only accept cookies scoped to YouTube's web origin.
		if domain != "youtube.com" && domain != "www.youtube.com" { continue }
		exp, err := strconv.ParseInt(p[4], 10, 64)
		if err != nil || exp < 0 || (exp > 0 && exp <= now.Unix()) { continue }
		if p[1] != "TRUE" && domain != "www.youtube.com" { continue }
		c := &http.Cookie{Name:p[5], Value:p[6], Path:p[2], Secure:p[3]=="TRUE"}
		if p[1] == "TRUE" { c.Domain = domain }
		if exp > 0 { c.Expires = time.Unix(exp,0) }
		if c.Valid() != nil { continue }
		u := &url.URL{Scheme:"https",Host:domain,Path:"/"}
		jar.SetCookies(u, []*http.Cookie{c})
	}
	if scanner.Err() != nil { return nil, errors.New("cookies.txt 형식을 읽을 수 없습니다") }
	if cookieAuthorization(jar, now) == "" { return nil, errors.New("유효한 YouTube 로그인 쿠키가 없습니다. cookies.txt를 다시 확인해 주세요") }
	return jar,nil
}

func cookieAuthorization(jar http.CookieJar, now time.Time) string {
	u,_ := url.Parse(youtubeOrigin + "/youtubei/v1/get_panel")
	values:=map[string]string{}
	for _, c := range jar.Cookies(u) { values[c.Name]=c.Value }
	timestamp := strconv.FormatInt(now.Unix(),10)
	var parts []string
	sapisid:=values["SAPISID"]
	if sapisid=="" { sapisid=values["__Secure-3PAPISID"] }
	for _, p:=range [][2]string{{"SAPISIDHASH",sapisid},{"SAPISID1PHASH",values["__Secure-1PAPISID"]},{"SAPISID3PHASH",values["__Secure-3PAPISID"]}} {
		if p[1]=="" { continue }
		h:=sha1.Sum([]byte(timestamp+" "+p[1]+" "+youtubeOrigin))
		parts=append(parts,fmt.Sprintf("%s %s_%x",p[0],timestamp,h))
	}
	return strings.Join(parts," ")
}

func configString(body []byte, key string) string {
	re:=regexp.MustCompile("\""+regexp.QuoteMeta(key)+"\"\\s*:\\s*(\"(?:[^\"\\\\]|\\\\.)*\"|[0-9]+)")
	m:=re.FindSubmatch(body)
	if len(m)!=2 { return "" }
	if m[1][0]!='"' { return string(m[1]) }
	var s string
	if json.Unmarshal(m[1],&s)!=nil { return "" }
	return s
}

func NewRemoteSession(ctx context.Context, path, video string, accountIndex string) (*RemoteSession,error) {
	if !videoID.MatchString(video) { return nil,errors.New("올바르지 않은 YouTube 영상 ID입니다") }
	if accountIndex!="" && !regexp.MustCompile("^[0-9]{1,2}$").MatchString(accountIndex) { return nil,errors.New("계정 인덱스는 0~99 사이의 숫자여야 합니다") }
	jar,err:=loadYouTubeCookies(path,time.Now())
	if err!=nil { return nil,err }
	client:=&http.Client{Jar:jar,Timeout:25*time.Second,CheckRedirect:func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme!="https" || req.URL.Host!="www.youtube.com" || len(via)>=5 { return http.ErrUseLastResponse }
		return nil
	}}
	address:=youtubeOrigin+"/watch?v="+url.QueryEscape(video)
	if accountIndex!="" { address+="&authuser="+url.QueryEscape(accountIndex) }
	req,err:=http.NewRequestWithContext(ctx,http.MethodGet,address,nil)
	if err!=nil { return nil,errors.New("YouTube 인증 요청을 생성하지 못했습니다") }
	req.Header.Set("Accept-Language","ko-KR,ko;q=0.9,en;q=0.8")
	res,err:=client.Do(req)
	if err!=nil { return nil,errors.New("YouTube에 연결하지 못했습니다") }
	defer res.Body.Close()
	if res.StatusCode!=200 { return nil,remoteStatus(res.StatusCode) }
	body,err:=io.ReadAll(io.LimitReader(res.Body,16*1024*1024))
	if err!=nil { return nil,errors.New("YouTube 초기 응답을 읽지 못했습니다") }
	version:=configString(body,"INNERTUBE_CLIENT_VERSION")
	if version=="" { return nil,errors.New("YouTube 웹 클라이언트 정보를 확인하지 못했습니다") }
	index:=configString(body,"SESSION_INDEX")
	if index=="" { index="0" }
	if accountIndex!="" && index!=accountIndex { return nil,errors.New("지정한 로그인 계정을 확인하지 못했습니다") }
	return &RemoteSession{http:client,version:version,visitor:configString(body,"VISITOR_DATA"),accountIndex:index,delegated:configString(body,"DELEGATED_SESSION_ID")},nil
}

func remoteStatus(status int) error {
	switch status {
	case 401,403: return errors.New("YouTube 인증 또는 재생목록 수정 권한을 확인해 주세요")
	case 429: return errors.New("YouTube 요청 제한에 도달했습니다. 잠시 후 목록을 다시 조회해 주세요")
	default: return fmt.Errorf("YouTube 요청에 실패했습니다 (HTTP %d)",status)
	}
}

func panelParams(video string) string {
	// Observed PAadd_to_playlist protobuf: field 111, 15-byte message,
	// field 1 = 11-byte video ID, field 5 = 4.
	data:=append([]byte{0xfa,0x06,0x0f,0x0a,0x0b},[]byte(video)...)
	data=append(data,0x28,0x04)
	return base64.RawURLEncoding.EncodeToString(data)
}

func (s *RemoteSession) post(ctx context.Context, endpoint, video string, fields map[string]any, out any) error {
	if endpoint!="/youtubei/v1/get_panel" && endpoint!="/youtubei/v1/browse/edit_playlist" { return errors.New("지원하지 않는 요청입니다") }
	fields["context"]=map[string]any{
		"client":map[string]any{"clientName":"WEB","clientVersion":s.version,"hl":"ko","gl":"KR","platform":"DESKTOP","visitorData":s.visitor},
		"user":map[string]any{"lockedSafetyMode":false},
		"request":map[string]any{"useSsl":true},
	}
	body,err:=json.Marshal(fields)
	if err!=nil { return errors.New("YouTube 요청을 구성하지 못했습니다") }
	req,err:=http.NewRequestWithContext(ctx,http.MethodPost,youtubeOrigin+endpoint+"?prettyPrint=false",bytes.NewReader(body))
	if err!=nil { return errors.New("YouTube 요청을 생성하지 못했습니다") }
	auth:=cookieAuthorization(s.http.Jar,time.Now())
	if auth=="" { return errors.New("YouTube 인증 쿠키가 만료되었습니다") }
	req.Header.Set("Authorization",auth)
	req.Header.Set("Content-Type","application/json")
	req.Header.Set("Accept","application/json")
	req.Header.Set("Origin",youtubeOrigin)
	req.Header.Set("X-Origin",youtubeOrigin)
	req.Header.Set("Referer",youtubeOrigin+"/watch?v="+video)
	req.Header.Set("X-Youtube-Client-Name","1")
	req.Header.Set("X-Youtube-Client-Version",s.version)
	req.Header.Set("X-Goog-AuthUser",s.accountIndex)
	req.Header.Set("X-Youtube-Bootstrap-Logged-In","true")
	if s.visitor!="" { req.Header.Set("X-Goog-Visitor-Id",s.visitor) }
	if s.delegated!="" { req.Header.Set("X-Goog-PageId",s.delegated) }
	res,err:=s.http.Do(req)
	if err!=nil { return errors.New("YouTube 연결이 중단되었습니다. 추가 결과는 다시 조회해 확인해 주세요") }
	defer res.Body.Close()
	if res.StatusCode!=200 { return remoteStatus(res.StatusCode) }
	if json.NewDecoder(io.LimitReader(res.Body,8*1024*1024)).Decode(out)!=nil { return errors.New("YouTube 응답 형식이 변경되었거나 올바르지 않습니다") }
	return nil
}

type webResponseContext struct {
	Web struct {
		LoggedOut *bool `json:"loggedOut"`
		DataSyncID string `json:"datasyncId"`
	} `json:"mainAppWebResponseContext"`
}
func (c webResponseContext) account() (string,error) {
	if c.Web.LoggedOut==nil || *c.Web.LoggedOut || c.Web.DataSyncID=="" { return "",errors.New("YouTube 로그인 계정을 확인하지 못했습니다. cookies.txt를 갱신해 주세요") }
	return fmt.Sprintf("%x",sha256.Sum256([]byte(c.Web.DataSyncID))),nil
}

type panelResponse struct {
	ResponseContext webResponseContext
	Content struct {
		SheetViewModel struct {
			Content struct {
				ListViewModel struct {
					ListItems []struct {
						Toggle struct {
							Default struct {
								Item struct {
									Title struct { Content string }
									Subtitle struct { Content string }
									RendererContext struct {
										CommandContext struct { OnTap json.RawMessage }
									}
								} `json:"listItemViewModel"`
							} `json:"defaultListItem"`
							InitialState struct { IsToggled *bool }
						} `json:"toggleableListItemViewModel"`
					}
				}
			}
		}
	}
}
type editEndpoint struct {
	PlaylistID string
	Params string
	Actions []struct { AddedVideoID string; Action string }
}

func findAddEndpoint(node any, video string) (editEndpoint,bool) {
	switch v:=node.(type) {
	case map[string]any:
		if endpoint,ok:=v["playlistEditEndpoint"];ok {
			raw,_:=json.Marshal(endpoint)
			var e editEndpoint
			if json.Unmarshal(raw,&e)==nil && (playlistID.MatchString(e.PlaylistID)||e.PlaylistID=="WL") && e.Params!="" {
				for _,action:=range e.Actions { if action.Action=="ACTION_ADD_VIDEO" && action.AddedVideoID==video { return e,true } }
			}
		}
		for _,child:=range v { if e,ok:=findAddEndpoint(child,video);ok { return e,true } }
	case []any:
		for _,child:=range v { if e,ok:=findAddEndpoint(child,video);ok { return e,true } }
	}
	return editEndpoint{},false
}

func parsePanel(resp panelResponse,video,index string) (RemotePlaylists,error) {
	account,err:=resp.ResponseContext.account()
	if err!=nil { return RemotePlaylists{},err }
	result:=RemotePlaylists{Account:account,AccountIndex:index,Playlists:[]RemotePlaylist{}}
	seen:=map[string]bool{}
	for _,row:=range resp.Content.SheetViewModel.Content.ListViewModel.ListItems {
		t:=row.Toggle
		item:=t.Default.Item
		if t.InitialState.IsToggled==nil || item.Title.Content=="" { continue }
		var node any
		if json.Unmarshal(item.RendererContext.CommandContext.OnTap,&node)!=nil { continue }
		e,ok:=findAddEndpoint(node,video)
		if !ok || seen[e.PlaylistID] { continue }
		seen[e.PlaylistID]=true
		result.Playlists=append(result.Playlists,RemotePlaylist{ID:e.PlaylistID,Name:item.Title.Content,Privacy:item.Subtitle.Content,ContainsVideo:*t.InitialState.IsToggled,params:e.Params})
	}
	if len(result.Playlists)==0 { return RemotePlaylists{},errors.New("추가할 수 있는 재생목록이 없거나 YouTube 목록 응답 형식이 변경되었습니다") }
	return result,nil
}

func (s *RemoteSession) List(ctx context.Context,video string) (RemotePlaylists,error) {
	if !videoID.MatchString(video) { return RemotePlaylists{},errors.New("올바르지 않은 영상 ID입니다") }
	var resp panelResponse
	err:=s.post(ctx,"/youtubei/v1/get_panel",video,map[string]any{"panelId":"PAadd_to_playlist","params":panelParams(video)},&resp)
	if err!=nil { return RemotePlaylists{},err }
	return parsePanel(resp,video,s.accountIndex)
}

func (s *RemoteSession) add(ctx context.Context, video, account string, target RemotePlaylist) error {
	var resp struct {
		ResponseContext webResponseContext
		Status string
		PlaylistEditResults []struct { PlaylistEditVideoAddedResultData struct { VideoID string; SetVideoID string } }
	}
	err:=s.post(ctx,"/youtubei/v1/browse/edit_playlist",video,map[string]any{"playlistId":target.ID,"params":target.params,"actions":[]map[string]string{{"action":"ACTION_ADD_VIDEO","addedVideoId":video}}},&resp)
	if err!=nil { return err }
	actual,err:=resp.ResponseContext.account()
	if err!=nil || actual!=account { return errors.New("추가 응답의 로그인 계정이 일치하지 않습니다") }
	if resp.Status=="STATUS_SUCCEEDED" {
		for _,result:=range resp.PlaylistEditResults { if result.PlaylistEditVideoAddedResultData.VideoID==video && result.PlaylistEditVideoAddedResultData.SetVideoID!="" { return nil } }
	}
	return errors.New("영상 추가 성공 여부를 확인할 수 없습니다. 목록을 다시 조회해 주세요")
}

// Copy uses the HAR-confirmed single-video operation. No blind retries or parallel writes.
// A failed or uncertain request stops the job; a subsequent run checks membership again.
func (s *RemoteSession) Copy(ctx context.Context, videos []string, account,targetID string, progress func(RemoteCopyResult)) RemoteCopyResult {
	result:=RemoteCopyResult{Total:len(videos),Remaining:len(videos)}
	if len(videos)==0 || len(videos)>MaxVideos || account=="" || (!playlistID.MatchString(targetID)&&targetID!="WL") { result.Error="잘못된 복사 요청입니다"; return result }
	for _,id:=range videos { if !videoID.MatchString(id) { result.Error="올바르지 않은 영상 ID가 포함되었습니다";return result } }
	for i,video:=range videos {
		if i>0 {
			select { case <-ctx.Done(): result.Error="작업이 중단되었습니다";return result;case <-time.After(350*time.Millisecond): }
		}
		lists,err:=s.List(ctx,video)
		if err!=nil { result.Error=err.Error();return result }
		if lists.Account!=account { result.Error="로그인 계정이 변경되었습니다. 목록을 다시 선택해 주세요";return result }
		var target *RemotePlaylist
		for _,p:=range lists.Playlists { if p.ID==targetID { target=&p;break } }
		if target==nil { result.Error="선택한 재생목록에 접근할 수 없습니다";return result }
		if target.ContainsVideo { result.Skipped++ } else {
			if err=s.add(ctx,video,account,*target);err!=nil { result.Error=err.Error();return result }
			result.Added++
		}
		result.Remaining--
		if progress!=nil { progress(result) }
	}
	return result
}
