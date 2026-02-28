package db

import (
	"database/sql"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	conn *sql.DB
}

type Photo struct {
	ID          int64
	Path        string
	Filename    string
	Size        int64
	Width       int
	Height      int
	TakenAt     *time.Time
	Latitude    *float64
	Longitude   *float64
	CameraModel string
	MimeType    string
	ModTime     time.Time
	IndexedAt   time.Time
}

func New(path string) (*DB, error) {
	conn, err := sql.Open("sqlite3", path+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return nil, err
	}

	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		conn.Close()
		return nil, err
	}

	return db, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS photos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		path TEXT UNIQUE NOT NULL,
		filename TEXT NOT NULL,
		size INTEGER NOT NULL,
		width INTEGER,
		height INTEGER,
		taken_at DATETIME,
		latitude REAL,
		longitude REAL,
		camera_model TEXT,
		mime_type TEXT,
		mod_time DATETIME NOT NULL,
		indexed_at DATETIME NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_photos_taken_at ON photos(taken_at);
	CREATE INDEX IF NOT EXISTS idx_photos_path ON photos(path);
	CREATE INDEX IF NOT EXISTS idx_photos_filename ON photos(filename);
	`
	_, err := db.conn.Exec(schema)
	return err
}

// PhotoExists checks if a photo is already indexed with the same mod time
func (db *DB) PhotoExists(path string, modTime time.Time) (bool, error) {
	var count int
	err := db.conn.QueryRow(
		"SELECT COUNT(*) FROM photos WHERE path = ? AND mod_time = ?",
		path, modTime,
	).Scan(&count)
	return count > 0, err
}

// InsertPhoto adds or updates a photo in the database
func (db *DB) InsertPhoto(p *Photo) error {
	_, err := db.conn.Exec(`
		INSERT INTO photos (path, filename, size, width, height, taken_at, 
		                    latitude, longitude, camera_model, mime_type, mod_time, indexed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(path) DO UPDATE SET
			filename = excluded.filename,
			size = excluded.size,
			width = excluded.width,
			height = excluded.height,
			taken_at = excluded.taken_at,
			latitude = excluded.latitude,
			longitude = excluded.longitude,
			camera_model = excluded.camera_model,
			mime_type = excluded.mime_type,
			mod_time = excluded.mod_time,
			indexed_at = excluded.indexed_at
	`, p.Path, p.Filename, p.Size, p.Width, p.Height, p.TakenAt,
		p.Latitude, p.Longitude, p.CameraModel, p.MimeType, p.ModTime, p.IndexedAt)
	return err
}

// GetPhotos retrieves photos, optionally grouped by date
func (db *DB) GetPhotos(limit, offset int) ([]Photo, error) {
	rows, err := db.conn.Query(`
		SELECT id, path, filename, size, width, height, taken_at,
		       latitude, longitude, camera_model, mime_type, mod_time, indexed_at
		FROM photos
		ORDER BY COALESCE(taken_at, mod_time) DESC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var photos []Photo
	for rows.Next() {
		var p Photo
		err := rows.Scan(&p.ID, &p.Path, &p.Filename, &p.Size, &p.Width, &p.Height,
			&p.TakenAt, &p.Latitude, &p.Longitude, &p.CameraModel, &p.MimeType,
			&p.ModTime, &p.IndexedAt)
		if err != nil {
			return nil, err
		}
		photos = append(photos, p)
	}
	return photos, rows.Err()
}

// GetPhotoByID retrieves a single photo by ID
func (db *DB) GetPhotoByID(id int64) (*Photo, error) {
	var p Photo
	err := db.conn.QueryRow(`
		SELECT id, path, filename, size, width, height, taken_at,
		       latitude, longitude, camera_model, mime_type, mod_time, indexed_at
		FROM photos WHERE id = ?
	`, id).Scan(&p.ID, &p.Path, &p.Filename, &p.Size, &p.Width, &p.Height,
		&p.TakenAt, &p.Latitude, &p.Longitude, &p.CameraModel, &p.MimeType,
		&p.ModTime, &p.IndexedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// GetPhotoCount returns the total number of photos
func (db *DB) GetPhotoCount() (int, error) {
	var count int
	err := db.conn.QueryRow("SELECT COUNT(*) FROM photos").Scan(&count)
	return count, err
}

// GetPhotosByDate retrieves photos grouped by date
func (db *DB) GetPhotosByDate() (map[string][]Photo, error) {
	rows, err := db.conn.Query(`
		SELECT id, path, filename, size, width, height, taken_at,
		       latitude, longitude, camera_model, mime_type, mod_time, indexed_at
		FROM photos
		ORDER BY COALESCE(taken_at, mod_time) DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	grouped := make(map[string][]Photo)
	for rows.Next() {
		var p Photo
		err := rows.Scan(&p.ID, &p.Path, &p.Filename, &p.Size, &p.Width, &p.Height,
			&p.TakenAt, &p.Latitude, &p.Longitude, &p.CameraModel, &p.MimeType,
			&p.ModTime, &p.IndexedAt)
		if err != nil {
			return nil, err
		}

		var dateKey string
		if p.TakenAt != nil {
			dateKey = p.TakenAt.Format("2006-01-02")
		} else {
			dateKey = p.ModTime.Format("2006-01-02")
		}
		grouped[dateKey] = append(grouped[dateKey], p)
	}
	return grouped, rows.Err()
}
