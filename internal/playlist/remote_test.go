package playlist

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRemotePanelParams(t *testing.T) {
	if got:=panelParams("JoW5cZ1jyP0");got!="-gYPCgtKb1c1Y1oxanlQMCgE" { t.Fatalf("unexpected params: %s",got) }
}
func TestRemotePanelParse(t *testing.T) {
	raw:=`{"responseContext":{"mainAppWebResponseContext":{"loggedOut":false,"datasyncId":"test-account"}},"content":{"sheetViewModel":{"content":{"listViewModel":{"listItems":[{"toggleableListItemViewModel":{"initialState":{"isToggled":true},"defaultListItem":{"listItemViewModel":{"title":{"content":"Test"},"subtitle":{"content":"Private"},"rendererContext":{"commandContext":{"onTap":{"parallelCommand":{"commands":[{"innertubeCommand":{"playlistEditEndpoint":{"playlistId":"PLtest123456","params":"IAE%3D","actions":[{"action":"ACTION_ADD_VIDEO","addedVideoId":"JoW5cZ1jyP0"}]}}}]}}}}}}}}]}}}}}`
	var resp panelResponse
	if err:=json.Unmarshal([]byte(raw),&resp);err!=nil { t.Fatal(err) }
	got,err:=parsePanel(resp,"JoW5cZ1jyP0","0")
	if err!=nil || len(got.Playlists)!=1 || !got.Playlists[0].ContainsVideo || got.Playlists[0].params!="IAE%3D" || got.Account=="" { t.Fatalf("bad parsed result: %+v %v",got,err) }
	if _,err:=parsePanel(resp,"AAAAAAAAAAA","0");err==nil { t.Fatal("mismatched video accepted") }
}
func TestRemoteCookieScope(t *testing.T) {
	path:=filepath.Join(t.TempDir(),"cookies.txt")
	data:="# Netscape HTTP Cookie File\n#HttpOnly_.youtube.com\tTRUE\t/\tTRUE\t0\tSAPISID\tfake-test-only\n.evil.example\tTRUE\t/\tTRUE\t0\tSAPISID\twrong\n"
	if err:=os.WriteFile(path,[]byte(data),0600);err!=nil { t.Fatal(err) }
	jar,err:=loadYouTubeCookies(path,time.Now())
	if err!=nil { t.Fatal(err) }
	if cookieAuthorization(jar,time.Unix(123,0))=="" { t.Fatal("missing auth") }
	if err:=os.WriteFile(path,[]byte("# Netscape HTTP Cookie File\n.youtube.com\tTRUE\t/\tTRUE\t1\tSAPISID\texpired\n"),0600);err!=nil { t.Fatal(err) }
	if _,err:=loadYouTubeCookies(path,time.Now());err==nil { t.Fatal("expired cookie accepted") }
}
