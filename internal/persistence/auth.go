package persistence

import (
    "database/sql"
    "errors"

    "github.com/MoonKim-isMe/yt-downloader/internal/auth"
)

func (d *Database) ListAuthProfiles() ([]auth.Profile, error) {
    rows, err := d.db.Query("SELECT id,name,kind,cookies_file,browser,created_at FROM auth_profiles ORDER BY created_at,id")
    if err != nil { return nil, err }
    defer rows.Close()
    profiles := make([]auth.Profile, 0)
    for rows.Next() {
        var p auth.Profile
        if err := rows.Scan(&p.ID, &p.Name, &p.Kind, &p.CookiesFile, &p.Browser, &p.CreatedAt); err != nil { return nil, err }
        profiles = append(profiles, p)
    }
    return profiles, rows.Err()
}

func (d *Database) GetAuthProfile(id string) (auth.Profile, error) {
    var p auth.Profile
    err := d.db.QueryRow("SELECT id,name,kind,cookies_file,browser,created_at FROM auth_profiles WHERE id=?", id).
        Scan(&p.ID, &p.Name, &p.Kind, &p.CookiesFile, &p.Browser, &p.CreatedAt)
    if errors.Is(err, sql.ErrNoRows) { return auth.Profile{}, errors.New("선택한 인증 프로필을 찾을 수 없습니다") }
    return p, err
}

func (d *Database) CreateAuthProfile(p auth.Profile) error {
    _, err := d.db.Exec("INSERT INTO auth_profiles(id,name,kind,cookies_file,browser,created_at) VALUES(?,?,?,?,?,?)",
        p.ID, p.Name, p.Kind, p.CookiesFile, p.Browser, p.CreatedAt)
    return err
}

func (d *Database) DeleteAuthProfile(id string) error {
    result, err := d.db.Exec("DELETE FROM auth_profiles WHERE id=?", id)
    if err != nil { return err }
    affected, err := result.RowsAffected()
    if err != nil { return err }
    if affected == 0 { return errors.New("삭제할 인증 프로필을 찾을 수 없습니다") }
    return nil
}
