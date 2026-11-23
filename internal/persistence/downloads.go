package persistence

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/MoonKim-isMe/yt-downloader/internal/downloader"
)

// SaveDownloadTask uses an increasing revision to prevent an older, delayed
// progress callback from overwriting a completed/cancelled state.
func (d *Database) SaveDownloadTask(t downloader.Task) error {
	if d == nil || d.db == nil {
		return errors.New("SQLite가 연결되지 않았습니다")
	}
	raw, err := json.Marshal(t)
	if err != nil {
		return err
	}
	_, err = d.db.Exec(`INSERT INTO download_tasks(id,json_value,revision,created_at) VALUES(?,?,?,?)
 ON CONFLICT(id) DO UPDATE SET json_value=excluded.json_value, revision=excluded.revision
 WHERE excluded.revision>=download_tasks.revision`, t.ID, string(raw), t.Revision, t.CreatedAt)
	return err
}
func (d *Database) ListDownloadTasks() ([]downloader.Task, error) {
	if d == nil || d.db == nil {
		return nil, errors.New("SQLite가 연결되지 않았습니다")
	}
	rows, err := d.db.Query(`SELECT json_value FROM download_tasks ORDER BY created_at ASC,id ASC LIMIT ?`, downloader.MaxTasks)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]downloader.Task, 0)
	for rows.Next() {
		var raw string
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		var t downloader.Task
		if err = json.Unmarshal([]byte(raw), &t); err != nil {
			return nil, fmt.Errorf("저장된 다운로드 작업이 손상되었습니다: %w", err)
		}
		if strings.TrimSpace(t.ID) == "" {
			return nil, errors.New("다운로드 ID가 비어 있습니다")
		}
		result = append(result, t)
	}
	return result, rows.Err()
}
func (d *Database) DeleteDownloadTasks(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, id := range ids {
		if _, err = tx.Exec(`DELETE FROM download_tasks WHERE id=?`, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}
