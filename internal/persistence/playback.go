package persistence

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/MoonKim-isMe/yt-downloader/internal/playback"
)

func (d *Database) LoadPlaybackState() (playback.State, error) {
	var raw string
	err := d.db.QueryRow(`SELECT json_value FROM playback_state WHERE id = 1`).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return playback.Default(), nil
	}
	if err != nil {
		return playback.State{}, fmt.Errorf("재생 상태를 불러올 수 없습니다: %w", err)
	}
	var value playback.State
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		return playback.State{}, fmt.Errorf("재생 상태 JSON이 올바르지 않습니다: %w", err)
	}
	return playback.Validate(value)
}

func (d *Database) SavePlaybackState(input playback.State) error {
	value, err := playback.Validate(input)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = d.db.Exec(`INSERT INTO playback_state (id, json_value, updated_at) VALUES (1, ?, ?)
		ON CONFLICT(id) DO UPDATE SET json_value=excluded.json_value, updated_at=excluded.updated_at`, string(raw), time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("재생 상태 저장에 실패했습니다: %w", err)
	}
	return nil
}
