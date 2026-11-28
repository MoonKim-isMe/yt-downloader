package settings

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestAuthenticationSettingsValidation(t *testing.T) {
	if _,err:=ValidateAuthentication(AuthenticationSettings{Enabled:true});err==nil { t.Fatal("enabled without path accepted") }
	if _,err:=ValidateAuthentication(AuthenticationSettings{CookiesFilePath:"relative.txt"});err==nil { t.Fatal("relative path accepted") }
	path:=filepath.Join(t.TempDir(),"cookies.txt")
	got,err:=ValidateAuthentication(AuthenticationSettings{Enabled:false,CookiesFilePath:" "+path+" "})
	if err!=nil || got.Enabled || got.CookiesFilePath!=path { t.Fatalf("unexpected result: %+v %v",got,err) }
	got,err=ValidateAuthentication(AuthenticationSettings{Enabled:true,CookiesFilePath:path})
	if err!=nil || !got.Enabled { t.Fatalf("valid settings rejected: %v",err) }
}
func TestAuthenticationSettingsLegacyJSON(t *testing.T) {
	value:=Default()
	if err:=json.Unmarshal([]byte(`{"theme":"dark","concurrentDownloads":4}`),&value);err!=nil { t.Fatal(err) }
	got,err:=Validate(value)
	if err!=nil || got.Authentication.Enabled || got.Authentication.CookiesFilePath!="" || got.Theme!="dark" { t.Fatalf("legacy settings not preserved: %+v %v",got,err) }
}
