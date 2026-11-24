package auth

import (
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestNewProfileAndBrowserArgs(t *testing.T) {
    p, err := NewProfile(" 내 Chrome ", "browser", "/ignored", "CHROME")
    if err != nil { t.Fatal(err) }
    if p.ID == "" || p.CreatedAt == "" || p.Name != "내 Chrome" || p.CookiesFile != "" {
        t.Fatalf("invalid profile: %+v", p)
    }
    args, err := p.Args()
    if err != nil || strings.Join(args, " ") != "--cookies-from-browser chrome" { t.Fatalf("%v, %v", args, err) }
    for _, browser := range []string{"vivaldi", "chrome:../../secrets", ""} {
        if _, err := NewProfile("test", "browser", "", browser); err == nil { t.Fatalf("accepted %q", browser) }
    }
}
func TestCookiesFileValidation(t *testing.T) {
    dir := t.TempDir()
    path := filepath.Join(dir, "cookies.txt")
    if err := os.WriteFile(path, []byte("# Netscape HTTP Cookie File\n.example.com\tTRUE\t/\tFALSE\t0\tA\tB\n"), 0o600); err != nil { t.Fatal(err) }
    p, err := NewProfile("내 계정", "cookies", path, "")
    if err != nil { t.Fatal(err) }
    args, err := p.Args()
    if err != nil || len(args) != 2 || args[0] != "--cookies" || args[1] != path { t.Fatalf("%v, %v", args, err) }
    if err := os.Remove(path); err != nil { t.Fatal(err) }
    if _, err := p.Args(); err == nil { t.Fatal("removed cookie file accepted") }
    if _, err := NewProfile("wrong", "cookies", "relative.txt", ""); err == nil { t.Fatal("relative path accepted") }
}
