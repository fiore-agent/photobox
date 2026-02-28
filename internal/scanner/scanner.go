package scanner

import (
	"crypto/md5"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/disintegration/imaging"
	"github.com/rwcarlsen/goexif/exif"

	"plex-for-photos/internal/db"
)

var supportedExtensions = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".gif":  "image/gif",
	".heic": "image/heic",
	".heif": "image/heif",
}

type Scanner struct {
	db       *db.DB
	thumbDir string
}

type ScanStats struct {
	Found      int
	Added      int
	Skipped    int
	Errors     int
	Thumbnails int
}

func New(database *db.DB, thumbDir string) *Scanner {
	return &Scanner{
		db:       database,
		thumbDir: thumbDir,
	}
}

func (s *Scanner) Scan(rootPath string) (*ScanStats, error) {
	stats := &ScanStats{}

	log.Printf("Scanning: %s", rootPath)

	err := filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			log.Printf("Error accessing %s: %v", path, err)
			return nil // Continue scanning
		}

		if d.IsDir() {
			// Skip hidden directories
			if strings.HasPrefix(d.Name(), ".") && d.Name() != "." {
				return filepath.SkipDir
			}
			return nil
		}

		// Check if it's a supported image
		ext := strings.ToLower(filepath.Ext(path))
		mimeType, ok := supportedExtensions[ext]
		if !ok {
			return nil
		}

		stats.Found++

		// Get file info
		info, err := d.Info()
		if err != nil {
			log.Printf("Error getting info for %s: %v", path, err)
			stats.Errors++
			return nil
		}

		// Check if already indexed with same mod time
		exists, err := s.db.PhotoExists(path, info.ModTime())
		if err != nil {
			log.Printf("Error checking existence for %s: %v", path, err)
			stats.Errors++
			return nil
		}
		if exists {
			stats.Skipped++
			return nil
		}

		// Process the photo
		photo, err := s.processPhoto(path, info, mimeType)
		if err != nil {
			log.Printf("Error processing %s: %v", path, err)
			stats.Errors++
			return nil
		}

		// Save to database
		if err := s.db.InsertPhoto(photo); err != nil {
			log.Printf("Error saving %s: %v", path, err)
			stats.Errors++
			return nil
		}

		// Generate thumbnail
		if err := s.generateThumbnail(path, photo); err != nil {
			log.Printf("Error generating thumbnail for %s: %v", path, err)
			// Don't count as error, photo is still indexed
		} else {
			stats.Thumbnails++
		}

		stats.Added++
		if stats.Added%100 == 0 {
			log.Printf("Progress: %d photos indexed...", stats.Added)
		}

		return nil
	})

	return stats, err
}

func (s *Scanner) processPhoto(path string, info fs.FileInfo, mimeType string) (*db.Photo, error) {
	photo := &db.Photo{
		Path:      path,
		Filename:  info.Name(),
		Size:      info.Size(),
		MimeType:  mimeType,
		ModTime:   info.ModTime(),
		IndexedAt: time.Now(),
	}

	// Try to extract EXIF data
	s.extractEXIF(path, photo)

	// Get image dimensions if not from EXIF
	if photo.Width == 0 || photo.Height == 0 {
		s.extractDimensions(path, photo)
	}

	return photo, nil
}

func (s *Scanner) extractEXIF(path string, photo *db.Photo) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	x, err := exif.Decode(f)
	if err != nil {
		return // No EXIF data or unsupported format
	}

	// Date taken
	if dt, err := x.DateTime(); err == nil {
		photo.TakenAt = &dt
	}

	// GPS coordinates
	if lat, lng, err := x.LatLong(); err == nil {
		photo.Latitude = &lat
		photo.Longitude = &lng
	}

	// Camera model
	if model, err := x.Get(exif.Model); err == nil {
		photo.CameraModel, _ = model.StringVal()
	}

	// Dimensions from EXIF
	if width, err := x.Get(exif.PixelXDimension); err == nil {
		if w, err := width.Int(0); err == nil {
			photo.Width = w
		}
	}
	if height, err := x.Get(exif.PixelYDimension); err == nil {
		if h, err := height.Int(0); err == nil {
			photo.Height = h
		}
	}
}

func (s *Scanner) extractDimensions(path string, photo *db.Photo) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	config, _, err := image.DecodeConfig(f)
	if err != nil {
		return
	}

	photo.Width = config.Width
	photo.Height = config.Height
}

func (s *Scanner) generateThumbnail(path string, photo *db.Photo) error {
	// Generate a hash-based filename to avoid path issues
	hash := fmt.Sprintf("%x", md5.Sum([]byte(path)))
	thumbPath := filepath.Join(s.thumbDir, hash+".jpg")

	// Skip if thumbnail already exists
	if _, err := os.Stat(thumbPath); err == nil {
		return nil
	}

	// Open and decode image
	img, err := imaging.Open(path, imaging.AutoOrientation(true))
	if err != nil {
		return fmt.Errorf("failed to open image: %w", err)
	}

	// Generate 300px thumbnail (good balance of size and quality)
	thumb := imaging.Fit(img, 300, 300, imaging.Lanczos)

	// Save thumbnail
	if err := imaging.Save(thumb, thumbPath, imaging.JPEGQuality(85)); err != nil {
		return fmt.Errorf("failed to save thumbnail: %w", err)
	}

	return nil
}

// GetThumbnailPath returns the path to a photo's thumbnail
func GetThumbnailPath(thumbDir, photoPath string) string {
	hash := fmt.Sprintf("%x", md5.Sum([]byte(photoPath)))
	return filepath.Join(thumbDir, hash+".jpg")
}
