package settings

import (
	"encoding/json"
	"testing"
)

func TestDownloadTransferSettings(t *testing.T) {
	value:=Default()
	if value.DownloadFragments!=2 || value.DownloadRateLimitKiB!=0 { t.Fatalf("unexpected defaults: %+v",value) }
	if err:=json.Unmarshal([]byte(`{"theme":"dark","concurrentDownloads":4}`),&value);err!=nil { t.Fatal(err) }
	got,err:=Validate(value)
	if err!=nil || got.DownloadFragments!=2 || got.DownloadRateLimitKiB!=0 { t.Fatalf("legacy settings failed: %+v %v",got,err) }
	for _,fragments:=range []int{1,2,4,8} {
		value.DownloadFragments=fragments
		value.DownloadRateLimitKiB=1536
		got,err:=Validate(value)
		if err!=nil || got.DownloadFragments!=fragments || got.DownloadRateLimitKiB!=1536 { t.Fatalf("valid settings rejected: %+v %v",got,err) }
	}
	value.DownloadFragments=3
	if _,err:=Validate(value);err==nil { t.Fatal("invalid fragment count accepted") }
	value.DownloadFragments=2
	for _,rate:=range []int64{-1,1048577} {
		value.DownloadRateLimitKiB=rate
		if _,err:=Validate(value);err==nil { t.Fatalf("invalid rate accepted: %d",rate) }
	}
	value.DownloadRateLimitKiB=1048576
	if _,err:=Validate(value);err!=nil { t.Fatal(err) }
}

func TestVODOutputFormat(t *testing.T) {
	value := Default()
	if value.VODOutputFormat != "mp4" { t.Fatal("unexpected default") }
	value.VODOutputFormat = ""
	if got, err := Validate(value); err != nil || got.VODOutputFormat != "mp4" { t.Fatalf("legacy format: %+v %v", got, err) }
	for _, format := range []string{"mp4", "mkv", "webm"} {
		value.VODOutputFormat = format
		got, err := Validate(value)
		if err != nil || got.VODOutputFormat != format { t.Fatalf("valid format: %+v %v", got, err) }
	}
	value.VODOutputFormat = "mp3"
	if _, err := Validate(value); err == nil { t.Fatal("invalid VOD format accepted") }
}
