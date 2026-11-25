package persistence

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/MoonKim-isMe/yt-downloader/internal/playlist"
)

func (d *Database) ListPlaylists() ([]playlist.List, error) {
	rows, err := d.db.Query(`SELECT id, name, source_id, source_url, created_at, updated_at FROM playlists ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	result := make([]playlist.List, 0)
	for rows.Next() {
		var p playlist.List
		if err := rows.Scan(&p.ID, &p.Name, &p.SourceID, &p.SourceURL, &p.CreatedAt, &p.UpdatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		p.Items = []playlist.Item{}
		result = append(result, p)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	// The connection pool is intentionally limited to one SQLite connection.
	for i := range result {
		entries, err := d.listItems(result[i].ID)
		if err != nil {
			return nil, err
		}
		result[i].Items = entries
	}
	return result, nil
}

func (d *Database) listItems(id int64) ([]playlist.Item, error) {
	rows, err := d.db.Query(`SELECT id, video_id, title, position FROM playlist_items WHERE playlist_id = ? ORDER BY position, id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]playlist.Item, 0)
	for rows.Next() {
		var item playlist.Item
		if err := rows.Scan(&item.ID, &item.VideoID, &item.Title, &item.Position); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (d *Database) getPlaylist(id int64) (playlist.List, error) {
	var p playlist.List
	err := d.db.QueryRow(`SELECT id,name,source_id,source_url,created_at,updated_at FROM playlists WHERE id=?`, id).
		Scan(&p.ID, &p.Name, &p.SourceID, &p.SourceURL, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return p, fmt.Errorf("재생목록을 찾을 수 없습니다")
	}
	if err != nil {
		return p, err
	}
	p.Items, err = d.listItems(id)
	return p, err
}

func (d *Database) CreatePlaylist(name string) (playlist.List, error) {
	clean, err := playlist.NormalizeName(name)
	if err != nil {
		return playlist.List{}, err
	}
	return d.createPlaylist(clean, "", "", nil)
}

// CreatePlaylistFromQueue validates the entire snapshot before inserting it atomically.
func (d *Database) CreatePlaylistFromQueue(name string, videos []playlist.Video) (playlist.List, error) {
	cleanName, err := playlist.NormalizeName(name)
	if err != nil {
		return playlist.List{}, err
	}
	if len(videos) == 0 || len(videos) > playlist.MaxVideos {
		return playlist.List{}, fmt.Errorf("저장할 영상은 1~%d개여야 합니다", playlist.MaxVideos)
	}
	clean := make([]playlist.Video, 0, len(videos))
	seen := make(map[string]bool, len(videos))
	for _, video := range videos {
		value, err := playlist.NormalizeVideo(video)
		if err != nil {
			return playlist.List{}, err
		}
		if !seen[value.ID] {
			clean = append(clean, value)
			seen[value.ID] = true
		}
	}
	return d.createPlaylist(cleanName, "", "", clean)
}

// UpdatePlaylistFromQueue atomically applies the complete ordered queue to a
// saved list. The list name, source metadata and retained item IDs stay intact.
func (d *Database) UpdatePlaylistFromQueue(id int64, videos []playlist.Video) (playlist.List, error) {
	if len(videos) > playlist.MaxVideos {
		return playlist.List{}, fmt.Errorf("저장할 영상은 최대 %d개입니다", playlist.MaxVideos)
	}
	clean := make([]playlist.Video, 0, len(videos))
	seen := make(map[string]bool, len(videos))
	for _, video := range videos {
		value, err := playlist.NormalizeVideo(video)
		if err != nil {
			return playlist.List{}, err
		}
		if !seen[value.ID] {
			seen[value.ID] = true
			clean = append(clean, value)
		}
	}
	tx, err := d.db.Begin()
	if err != nil {
		return playlist.List{}, err
	}
	defer tx.Rollback()
	var result playlist.List
	err = tx.QueryRow(`SELECT id,name,source_id,source_url,created_at,updated_at FROM playlists WHERE id=?`, id).
		Scan(&result.ID, &result.Name, &result.SourceID, &result.SourceURL, &result.CreatedAt, &result.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return playlist.List{}, fmt.Errorf("재생목록을 찾을 수 없습니다. 새 목록으로 저장해 주세요")
	}
	if err != nil {
		return playlist.List{}, err
	}
	rows, err := tx.Query(`SELECT video_id FROM playlist_items WHERE playlist_id=?`, id)
	if err != nil {
		return playlist.List{}, err
	}
	var removed []string
	for rows.Next() {
		var videoID string
		if err = rows.Scan(&videoID); err != nil {
			rows.Close()
			return playlist.List{}, err
		}
		if !seen[videoID] {
			removed = append(removed, videoID)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return playlist.List{}, err
	}
	for _, videoID := range removed {
		if _, err = tx.Exec(`DELETE FROM playlist_items WHERE playlist_id=? AND video_id=?`, id, videoID); err != nil {
			return playlist.List{}, err
		}
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result.Items = make([]playlist.Item, 0, len(clean))
	for pos, video := range clean {
		if _, err = tx.Exec(`INSERT INTO playlist_items(playlist_id,video_id,title,position,added_at) VALUES(?,?,?,?,?)
			ON CONFLICT(playlist_id,video_id) DO UPDATE SET title=excluded.title, position=excluded.position`, id, video.ID, video.Title, pos, now); err != nil {
			return playlist.List{}, err
		}
		var item playlist.Item
		if err = tx.QueryRow(`SELECT id,video_id,title,position FROM playlist_items WHERE playlist_id=? AND video_id=?`, id, video.ID).
			Scan(&item.ID, &item.VideoID, &item.Title, &item.Position); err != nil {
			return playlist.List{}, err
		}
		result.Items = append(result.Items, item)
	}
	if _, err = tx.Exec(`UPDATE playlists SET updated_at=? WHERE id=?`, now, id); err != nil {
		return playlist.List{}, err
	}
	result.UpdatedAt = now
	if err = tx.Commit(); err != nil {
		return playlist.List{}, err
	}
	return result, nil
}

func (d *Database) ImportPlaylist(input playlist.Preview) (playlist.List, error) {
	safe, err := playlist.NormalizePreview(input)
	if err != nil {
		return playlist.List{}, err
	}
	return d.createPlaylist(safe.Name, safe.SourceID, safe.SourceURL, safe.Videos)
}

func (d *Database) createPlaylist(name, sourceID, sourceURL string, videos []playlist.Video) (playlist.List, error) {
	tx, err := d.db.Begin()
	if err != nil {
		return playlist.List{}, err
	}
	defer tx.Rollback()
	var count int
	if err = tx.QueryRow(`SELECT COUNT(*) FROM playlists`).Scan(&count); err != nil {
		return playlist.List{}, err
	}
	if count >= playlist.MaxPlaylists {
		return playlist.List{}, fmt.Errorf("재생목록은 최대 %d개까지 저장할 수 있습니다", playlist.MaxPlaylists)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	res, err := tx.Exec(`INSERT INTO playlists (name,source_id,source_url,created_at,updated_at) VALUES(?,?,?,?,?)`, name, sourceID, sourceURL, now, now)
	if err != nil {
		return playlist.List{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return playlist.List{}, err
	}
	for i, v := range videos {
		_, err = tx.Exec(`INSERT INTO playlist_items (playlist_id,video_id,title,position,added_at) VALUES(?,?,?,?,?)`, id, v.ID, v.Title, i, now)
		if err != nil {
			return playlist.List{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return playlist.List{}, err
	}
	return d.getPlaylist(id)
}

func (d *Database) RenamePlaylist(id int64, name string) (playlist.List, error) {
	clean, err := playlist.NormalizeName(name)
	if err != nil {
		return playlist.List{}, err
	}
	res, err := d.db.Exec(`UPDATE playlists SET name=?,updated_at=? WHERE id=?`, clean, time.Now().UTC().Format(time.RFC3339Nano), id)
	if err != nil {
		return playlist.List{}, err
	}
	changed, _ := res.RowsAffected()
	if changed == 0 {
		return playlist.List{}, fmt.Errorf("재생목록을 찾을 수 없습니다")
	}
	return d.getPlaylist(id)
}

func (d *Database) DeletePlaylist(id int64) error {
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`DELETE FROM playlists WHERE id=?`, id)
	if err != nil {
		return err
	}
	changed, _ := res.RowsAffected()
	if changed == 0 {
		return fmt.Errorf("재생목록을 찾을 수 없습니다")
	}
	if _, err = tx.Exec(`UPDATE playlist_selection SET playlist_id=0 WHERE playlist_id=?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (d *Database) AddPlaylistVideos(id int64, videos []playlist.Video) (playlist.List, error) {
	if len(videos) == 0 || len(videos) > playlist.MaxVideos {
		return playlist.List{}, fmt.Errorf("추가할 영상은 1~%d개여야 합니다", playlist.MaxVideos)
	}
	clean := make([]playlist.Video, 0, len(videos))
	seen := map[string]bool{}
	for _, v := range videos {
		next, err := playlist.NormalizeVideo(v)
		if err != nil {
			return playlist.List{}, err
		}
		if !seen[next.ID] {
			clean = append(clean, next)
			seen[next.ID] = true
		}
	}
	tx, err := d.db.Begin()
	if err != nil {
		return playlist.List{}, err
	}
	defer tx.Rollback()
	var count int
	if err = tx.QueryRow(`SELECT COUNT(*) FROM playlists WHERE id=?`, id).Scan(&count); err != nil {
		return playlist.List{}, err
	}
	if count == 0 {
		return playlist.List{}, fmt.Errorf("재생목록을 찾을 수 없습니다")
	}
	var existingCount, maxPosition int
	if err = tx.QueryRow(`SELECT COUNT(*),COALESCE(MAX(position),-1) FROM playlist_items WHERE playlist_id=?`, id).Scan(&existingCount, &maxPosition); err != nil {
		return playlist.List{}, err
	}
	var newCount int
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for _, v := range clean {
		var exists int
		if err = tx.QueryRow(`SELECT COUNT(*) FROM playlist_items WHERE playlist_id=? AND video_id=?`, id, v.ID).Scan(&exists); err != nil {
			return playlist.List{}, err
		}
		if exists != 0 {
			continue
		}
		if existingCount+newCount >= playlist.MaxVideos {
			return playlist.List{}, fmt.Errorf("재생목록에는 영상 %d개까지 저장할 수 있습니다", playlist.MaxVideos)
		}
		_, err = tx.Exec(`INSERT INTO playlist_items(playlist_id,video_id,title,position,added_at) VALUES(?,?,?,?,?)`, id, v.ID, v.Title, maxPosition+newCount+1, now)
		if err != nil {
			return playlist.List{}, err
		}
		newCount++
	}
	if newCount > 0 {
		if _, err = tx.Exec(`UPDATE playlists SET updated_at=? WHERE id=?`, now, id); err != nil {
			return playlist.List{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return playlist.List{}, err
	}
	return d.getPlaylist(id)
}

func (d *Database) RemovePlaylistVideo(playlistID, itemID int64) (playlist.List, error) {
	tx, err := d.db.Begin()
	if err != nil {
		return playlist.List{}, err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`DELETE FROM playlist_items WHERE id=? AND playlist_id=?`, itemID, playlistID)
	if err != nil {
		return playlist.List{}, err
	}
	changed, _ := res.RowsAffected()
	if changed == 0 {
		return playlist.List{}, fmt.Errorf("영상을 찾을 수 없습니다")
	}
	if _, err = tx.Exec(`UPDATE playlists SET updated_at=? WHERE id=?`, time.Now().UTC().Format(time.RFC3339Nano), playlistID); err != nil {
		return playlist.List{}, err
	}
	if err = tx.Commit(); err != nil {
		return playlist.List{}, err
	}
	return d.getPlaylist(playlistID)
}

func (d *Database) ReorderPlaylist(playlistID int64, ids []int64) (playlist.List, error) {
	tx, err := d.db.Begin()
	if err != nil {
		return playlist.List{}, err
	}
	defer tx.Rollback()
	var exists int
	if err = tx.QueryRow(`SELECT COUNT(*) FROM playlists WHERE id=?`, playlistID).Scan(&exists); err != nil {
		return playlist.List{}, err
	}
	if exists == 0 {
		return playlist.List{}, fmt.Errorf("재생목록을 찾을 수 없습니다")
	}
	rows, err := tx.Query(`SELECT id FROM playlist_items WHERE playlist_id=?`, playlistID)
	if err != nil {
		return playlist.List{}, err
	}
	valid := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return playlist.List{}, err
		}
		valid[id] = true
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return playlist.List{}, err
	}
	rows.Close()
	if len(valid) != len(ids) {
		return playlist.List{}, fmt.Errorf("영상 순서 정보가 일치하지 않습니다")
	}
	encountered := map[int64]bool{}
	for pos, id := range ids {
		if !valid[id] || encountered[id] {
			return playlist.List{}, fmt.Errorf("중복되거나 존재하지 않는 영상 ID가 있습니다")
		}
		encountered[id] = true
		if _, err = tx.Exec(`UPDATE playlist_items SET position=? WHERE playlist_id=? AND id=?`, pos, playlistID, id); err != nil {
			return playlist.List{}, err
		}
	}
	if _, err = tx.Exec(`UPDATE playlists SET updated_at=? WHERE id=?`, time.Now().UTC().Format(time.RFC3339Nano), playlistID); err != nil {
		return playlist.List{}, err
	}
	if err = tx.Commit(); err != nil {
		return playlist.List{}, err
	}
	return d.getPlaylist(playlistID)
}

func (d *Database) LoadSelectedPlaylistID() (int64, error) {
	var id int64
	err := d.db.QueryRow(`SELECT playlist_id FROM playlist_selection WHERE id=1`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

func (d *Database) SaveSelectedPlaylistID(id int64) error {
	if id != 0 {
		var count int
		if err := d.db.QueryRow(`SELECT COUNT(*) FROM playlists WHERE id=?`, id).Scan(&count); err != nil {
			return err
		}
		if count == 0 {
			return fmt.Errorf("재생목록을 찾을 수 없습니다")
		}
	}
	_, err := d.db.Exec(`INSERT INTO playlist_selection(id,playlist_id) VALUES(1,?) ON CONFLICT(id) DO UPDATE SET playlist_id=excluded.playlist_id`, id)
	return err
}
