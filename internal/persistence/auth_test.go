package persistence

import (
    "testing"
    "github.com/MoonKim-isMe/yt-downloader/internal/auth"
)

func TestAuthProfilePersistence(t *testing.T) {
    db, err := Open(":memory:")
    if err != nil { t.Fatal(err) }
    defer db.Close()
    p, err := auth.NewProfile("테스트", "browser", "", "edge")
    if err != nil { t.Fatal(err) }
    if err := db.CreateAuthProfile(p); err != nil { t.Fatal(err) }
    profiles, err := db.ListAuthProfiles()
    if err != nil || len(profiles) != 1 || profiles[0].ID != p.ID { t.Fatalf("%v %v", profiles, err) }
    fetched, err := db.GetAuthProfile(p.ID)
    if err != nil || fetched.Browser != "edge" { t.Fatalf("%+v %v", fetched, err) }
    if err := db.DeleteAuthProfile(p.ID); err != nil { t.Fatal(err) }
    if _, err := db.GetAuthProfile(p.ID); err == nil { t.Fatal("deleted profile still exists") }
}
