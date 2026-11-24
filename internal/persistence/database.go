package persistence

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/MoonKim-isMe/yt-downloader/internal/settings"
	_ "modernc.org/sqlite"
)

const appDir = "YouTube Player & Downloader"

type Database struct {
	db   *sql.DB
	path string
}

func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("사용자 설정 경로를 찾을 수 없습니다: %w", err)
	}
	if dir == "" {
		return "", errors.New("사용자 설정 경로가 비어 있습니다")
	}
	return filepath.Join(dir, appDir, "data.sqlite3"), nil
}

func Open(path string) (*Database, error) {
	if path == "" {
		return nil, errors.New("SQLite 경로가 필요합니다")
	}
	if path != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return nil, fmt.Errorf("데이터 폴더 생성 실패: %w", err)
		}
	}
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	conn.SetMaxOpenConns(1)
	conn.SetMaxIdleConns(1)
	for _, query := range []string{"PRAGMA foreign_keys = ON", "PRAGMA busy_timeout = 5000"} {
		if _, err = conn.Exec(query); err != nil {
			conn.Close()
			return nil, err
		}
	}
	if path != ":memory:" {
		if _, err = conn.Exec("PRAGMA journal_mode = WAL"); err != nil {
			conn.Close()
			return nil, err
		}
	}
	if _, err = conn.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		conn.Close()
		return nil, err
	}
	if _, err = conn.Exec(`CREATE TABLE IF NOT EXISTS app_settings (id INTEGER PRIMARY KEY CHECK(id = 1), json_value TEXT NOT NULL, updated_at TEXT NOT NULL)`); err != nil {
		conn.Close()
		return nil, err
	}
	if _, err = conn.Exec(`INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES (1, ?)`, time.Now().UTC().Format(time.RFC3339)); err != nil {
		conn.Close()
		return nil, err
	}
	if _, err = conn.Exec(`CREATE TABLE IF NOT EXISTS playback_state (id INTEGER PRIMARY KEY CHECK(id = 1), json_value TEXT NOT NULL, updated_at TEXT NOT NULL)`); err != nil {
		conn.Close()
		return nil, err
	}
	if _, err = conn.Exec(`INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES (2, ?)`, time.Now().UTC().Format(time.RFC3339)); err != nil {
		conn.Close()
		return nil, err
	}
	// Version 3: independently editable local playlists; they never mutate YouTube originals.
	for _, query := range []string{
		`CREATE TABLE IF NOT EXISTS playlists (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            name TEXT NOT NULL,
            source_id TEXT NOT NULL DEFAULT '',
            source_url TEXT NOT NULL DEFAULT '',
            created_at TEXT NOT NULL,
            updated_at TEXT NOT NULL
        )`,
		`CREATE TABLE IF NOT EXISTS playlist_items (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            playlist_id INTEGER NOT NULL REFERENCES playlists(id) ON DELETE CASCADE,
            video_id TEXT NOT NULL,
            title TEXT NOT NULL,
            position INTEGER NOT NULL,
            added_at TEXT NOT NULL,
            UNIQUE(playlist_id, video_id)
        )`,
		`CREATE INDEX IF NOT EXISTS idx_playlist_items_order ON playlist_items(playlist_id, position, id)`,
		`CREATE TABLE IF NOT EXISTS playlist_selection (id INTEGER PRIMARY KEY CHECK(id = 1), playlist_id INTEGER NOT NULL DEFAULT 0)`,
	} {
		if _, err = conn.Exec(query); err != nil {
			conn.Close()
			return nil, err
		}
	}
	if _, err = conn.Exec(`INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES (3, ?)`, time.Now().UTC().Format(time.RFC3339)); err != nil {
		conn.Close()
		return nil, err
	}
	// Version 4: durable task progress and retryable interrupted downloads.
	if _, err = conn.Exec(`CREATE TABLE IF NOT EXISTS download_tasks (
		id TEXT PRIMARY KEY,
		json_value TEXT NOT NULL,
		revision INTEGER NOT NULL,
		created_at TEXT NOT NULL
	)`); err != nil {
		conn.Close()
		return nil, err
	}
	if _, err = conn.Exec(`INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES (4, ?)`, time.Now().UTC().Format(time.RFC3339)); err != nil {
		conn.Close()
		return nil, err
	}

    // Version 5: only references to locally managed auth sources are stored.
    if _, err = conn.Exec(`CREATE TABLE IF NOT EXISTS auth_profiles (
        id TEXT PRIMARY KEY,
        name TEXT NOT NULL,
        kind TEXT NOT NULL,
        cookies_file TEXT NOT NULL DEFAULT '',
        browser TEXT NOT NULL DEFAULT '',
        created_at TEXT NOT NULL
    )`); err != nil {
        conn.Close()
        return nil, err
    }
    if _, err = conn.Exec(`INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES (5, ?)`, time.Now().UTC().Format(time.RFC3339)); err != nil {
        conn.Close()
        return nil, err
    }
	return &Database{db: conn, path: path}, nil
}

func (d *Database) Path() string { return d.path }
func (d *Database) Close() error {
	if d == nil || d.db == nil {
		return nil
	}
	return d.db.Close()
}

func (d *Database) LoadSettings() (settings.AppSettings, error) {
	value := settings.Default()
	var raw string
	err := d.db.QueryRow("SELECT json_value FROM app_settings WHERE id = 1").Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return value, nil
	}
	if err != nil {
		return settings.AppSettings{}, err
	}
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		return settings.AppSettings{}, fmt.Errorf("저장된 설정을 읽을 수 없습니다: %w", err)
	}
	return settings.Validate(value)
}

func (d *Database) SaveSettings(next settings.AppSettings) error {
	value, err := settings.Validate(next)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = d.db.Exec(`INSERT INTO app_settings(id,json_value,updated_at) VALUES (1,?,?)
		ON CONFLICT(id) DO UPDATE SET json_value=excluded.json_value, updated_at=excluded.updated_at`,
		strings.TrimSpace(string(payload)), time.Now().UTC().Format(time.RFC3339Nano))
	return err
}
