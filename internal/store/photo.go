package store

import (
	"database/sql"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/thein3rovert/gallery/internal/model"
)

type PhotoStore struct {
	db *sql.DB
}

func NewPhotoStore(db *sql.DB) *PhotoStore {
	return &PhotoStore{db: db}
}

const (
	photoCols         = `id, filename, path, thumbnail_path, preview_path, blur_data_url, width, height, caption, description, camera, lens, aperture, shutter_speed, iso, location, date_taken, created_at`
	photoColsPrefixed = `p.id, p.filename, p.path, p.thumbnail_path, p.preview_path, p.blur_data_url, p.width, p.height, p.caption, p.description, p.camera, p.lens, p.aperture, p.shutter_speed, p.iso, p.location, p.date_taken, p.created_at`
)

type rowScanner interface {
	Scan(dest ...any) error
}

func scanPhoto(scanner rowScanner) (model.Photo, error) {
	var p model.Photo
	var (
		thumbnailPath sql.NullString
		previewPath   sql.NullString
		blurDataURL   sql.NullString
		width         sql.NullInt64
		height        sql.NullInt64
		caption       sql.NullString
		description   sql.NullString
		camera        sql.NullString
		lens          sql.NullString
		aperture      sql.NullString
		shutterSpeed  sql.NullString
		iso           sql.NullString
		location      sql.NullString
		dateTaken     sql.NullString
	)
	err := scanner.Scan(
		&p.ID, &p.Filename, &p.Path, &thumbnailPath, &previewPath, &blurDataURL, &width, &height, &caption, &description,
		&camera, &lens, &aperture, &shutterSpeed, &iso,
		&location, &dateTaken, &p.CreatedAt,
	)
	if err != nil {
		return p, err
	}
	p.ThumbnailPath = thumbnailPath.String
	p.PreviewPath = previewPath.String
	p.BlurDataURL = blurDataURL.String
	p.Width = int(width.Int64)
	p.Height = int(height.Int64)
	p.Caption = caption.String
	p.Description = description.String
	p.Camera = camera.String
	p.Lens = lens.String
	p.Aperture = aperture.String
	p.ShutterSpeed = shutterSpeed.String
	p.ISO = iso.String
	p.Location = location.String
	p.DateTaken = dateTaken.String
	p.Tags = []model.Tag{}
	return p, nil
}

func (s *PhotoStore) loadTagsForPhotos(photos []model.Photo) error {
	if len(photos) == 0 {
		return nil
	}

	placeholders := make([]string, len(photos))
	args := make([]any, len(photos))
	byID := make(map[string]int, len(photos))
	for i, p := range photos {
		placeholders[i] = "?"
		args[i] = p.ID
		byID[p.ID] = i
		photos[i].Tags = []model.Tag{}
	}

	query := `SELECT pt.photo_id, t.id, t.name
		FROM photo_tags pt
		JOIN tags t ON t.id = pt.tag_id
		WHERE pt.photo_id IN (` + strings.Join(placeholders, ",") + `)
		ORDER BY t.name`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var photoID string
		var tag model.Tag
		if err := rows.Scan(&photoID, &tag.ID, &tag.Name); err != nil {
			return err
		}
		if idx, ok := byID[photoID]; ok {
			photos[idx].Tags = append(photos[idx].Tags, tag)
		}
	}
	return rows.Err()
}

func (s *PhotoStore) SavePhoto(p *model.Photo) error {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now()
	}
	_, err := s.db.Exec(
		`INSERT INTO photos (id, filename, path, thumbnail_path, preview_path, blur_data_url, width, height, caption, description, camera, lens, aperture, shutter_speed, iso, location, date_taken, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.Filename, p.Path, p.ThumbnailPath, p.PreviewPath, p.BlurDataURL, p.Width, p.Height, p.Caption, p.Description,
		p.Camera, p.Lens, p.Aperture, p.ShutterSpeed, p.ISO,
		p.Location, p.DateTaken, p.CreatedAt,
	)
	if err != nil {
		log.Printf("SavePhoto error: %v", err)
		return err
	}
	log.Printf("SavePhoto: id=%s filename=%s", p.ID, p.Filename)
	return nil
}

func (s *PhotoStore) GetPhotoByID(id string) (*model.Photo, error) {
	row := s.db.QueryRow(`SELECT `+photoCols+` FROM photos WHERE id = ?`, id)
	p, err := scanPhoto(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	tags, err := s.GetPhotoTags(p.ID)
	if err != nil {
		return nil, err
	}
	p.Tags = tags
	return &p, nil
}

func (s *PhotoStore) UpdatePhoto(p *model.Photo) error {
	_, err := s.db.Exec(
		`UPDATE photos SET thumbnail_path=?, preview_path=?, blur_data_url=?, width=?, height=?, caption=?, description=?, camera=?, lens=?, aperture=?, shutter_speed=?, iso=?, location=?, date_taken=? WHERE id=?`,
		p.ThumbnailPath, p.PreviewPath, p.BlurDataURL, p.Width, p.Height, p.Caption, p.Description, p.Camera, p.Lens, p.Aperture, p.ShutterSpeed, p.ISO, p.Location, p.DateTaken, p.ID,
	)
	if err != nil {
		log.Printf("UpdatePhoto error: %v", err)
		return err
	}
	return nil
}

func (s *PhotoStore) ListPhotos() ([]model.Photo, error) {
	rows, err := s.db.Query(`SELECT ` + photoCols + ` FROM photos ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	photos := []model.Photo{}
	for rows.Next() {
		p, err := scanPhoto(rows)
		if err != nil {
			return nil, err
		}
		photos = append(photos, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.loadTagsForPhotos(photos); err != nil {
		return nil, err
	}
	return photos, nil
}

func (s *PhotoStore) ListPhotosPage(limit, offset int) ([]model.Photo, int, error) {
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM photos`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.Query(`SELECT `+photoCols+` FROM photos ORDER BY created_at DESC LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	photos := []model.Photo{}
	for rows.Next() {
		p, err := scanPhoto(rows)
		if err != nil {
			return nil, 0, err
		}
		photos = append(photos, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if err := s.loadTagsForPhotos(photos); err != nil {
		return nil, 0, err
	}
	return photos, total, nil
}

func (s *PhotoStore) SaveTag(name string) (int64, error) {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO tags (name) VALUES (?)`, name)
	if err != nil {
		return 0, err
	}
	var id int64
	err = s.db.QueryRow(`SELECT id FROM tags WHERE name = ?`, name).Scan(&id)
	return id, err
}

func (s *PhotoStore) AddTagToPhoto(photoID string, tagID int64) error {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO photo_tags (photo_id, tag_id) VALUES (?, ?)`, photoID, tagID)
	return err
}

func (s *PhotoStore) ReplacePhotoTags(photoID string, tagNames []string) ([]model.Tag, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if _, err := tx.Exec(`DELETE FROM photo_tags WHERE photo_id = ?`, photoID); err != nil {
		return nil, err
	}

	seen := make(map[string]struct{}, len(tagNames))
	for _, raw := range tagNames {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		if _, dup := seen[name]; dup {
			continue
		}
		seen[name] = struct{}{}

		if _, err := tx.Exec(`INSERT OR IGNORE INTO tags (name) VALUES (?)`, name); err != nil {
			return nil, err
		}
		var tagID int64
		if err := tx.QueryRow(`SELECT id FROM tags WHERE name = ?`, name).Scan(&tagID); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(`INSERT OR IGNORE INTO photo_tags (photo_id, tag_id) VALUES (?, ?)`, photoID, tagID); err != nil {
			return nil, err
		}
	}

	rows, err := tx.Query(`SELECT t.id, t.name FROM tags t JOIN photo_tags pt ON pt.tag_id = t.id WHERE pt.photo_id = ? ORDER BY t.name`, photoID)
	if err != nil {
		return nil, err
	}
	tags := []model.Tag{}
	for rows.Next() {
		var t model.Tag
		if err := rows.Scan(&t.ID, &t.Name); err != nil {
			rows.Close()
			return nil, err
		}
		tags = append(tags, t)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return tags, nil
}

func (s *PhotoStore) ListTags() ([]model.Tag, error) {
	rows, err := s.db.Query(`SELECT id, name FROM tags ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := []model.Tag{}
	for rows.Next() {
		var t model.Tag
		if err := rows.Scan(&t.ID, &t.Name); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

func (s *PhotoStore) GetPhotoTags(photoID string) ([]model.Tag, error) {
	rows, err := s.db.Query(`SELECT t.id, t.name FROM tags t JOIN photo_tags pt ON pt.tag_id = t.id WHERE pt.photo_id = ? ORDER BY t.name`, photoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := []model.Tag{}
	for rows.Next() {
		var t model.Tag
		if err := rows.Scan(&t.ID, &t.Name); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

func (s *PhotoStore) DeletePhoto(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if _, err := tx.Exec(`DELETE FROM photo_tags WHERE photo_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM photos WHERE id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *PhotoStore) SearchPhotos(query string) ([]model.Photo, error) {
	pattern := "%" + query + "%"
	rows, err := s.db.Query(`SELECT `+photoCols+` FROM photos WHERE caption LIKE ? OR filename LIKE ? OR camera LIKE ? OR location LIKE ? ORDER BY created_at DESC`, pattern, pattern, pattern, pattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	photos := []model.Photo{}
	for rows.Next() {
		p, err := scanPhoto(rows)
		if err != nil {
			return nil, err
		}
		photos = append(photos, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.loadTagsForPhotos(photos); err != nil {
		return nil, err
	}
	return photos, nil
}

func (s *PhotoStore) GetPhotoByTag(tagName string) ([]model.Photo, error) {
	rows, err := s.db.Query(`SELECT `+photoColsPrefixed+` FROM photos p JOIN photo_tags pt ON pt.photo_id = p.id JOIN tags t ON t.id = pt.tag_id WHERE t.name = ? ORDER BY p.created_at DESC`, tagName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	photos := []model.Photo{}
	for rows.Next() {
		p, err := scanPhoto(rows)
		if err != nil {
			return nil, err
		}
		photos = append(photos, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.loadTagsForPhotos(photos); err != nil {
		return nil, err
	}
	return photos, nil
}
