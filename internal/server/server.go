package server

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"plex-for-photos/internal/db"
	"plex-for-photos/internal/scanner"
)

type Server struct {
	db       *db.DB
	thumbDir string
	webFS    embed.FS
	mux      *http.ServeMux
}

func New(database *db.DB, thumbDir string, webFS embed.FS) *Server {
	s := &Server{
		db:       database,
		thumbDir: thumbDir,
		webFS:    webFS,
		mux:      http.NewServeMux(),
	}
	s.setupRoutes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) setupRoutes() {
	// API routes
	s.mux.HandleFunc("/api/photos", s.handlePhotos)
	s.mux.HandleFunc("/api/photos/", s.handlePhoto)
	s.mux.HandleFunc("/api/stats", s.handleStats)

	// Serve thumbnails
	s.mux.HandleFunc("/thumbs/", s.handleThumbnail)

	// Serve original photos
	s.mux.HandleFunc("/photo/", s.handleOriginal)

	// Serve static files from embedded filesystem
	webContent, err := fs.Sub(s.webFS, "web")
	if err != nil {
		log.Printf("Warning: could not access web directory: %v", err)
		return
	}
	s.mux.Handle("/", http.FileServer(http.FS(webContent)))
}

type PhotoResponse struct {
	ID          int64    `json:"id"`
	Filename    string   `json:"filename"`
	Width       int      `json:"width,omitempty"`
	Height      int      `json:"height,omitempty"`
	TakenAt     string   `json:"takenAt,omitempty"`
	Latitude    *float64 `json:"latitude,omitempty"`
	Longitude   *float64 `json:"longitude,omitempty"`
	CameraModel string   `json:"cameraModel,omitempty"`
	ThumbURL    string   `json:"thumbUrl"`
	PhotoURL    string   `json:"photoUrl"`
}

type DateGroup struct {
	Date   string          `json:"date"`
	Photos []PhotoResponse `json:"photos"`
}

func (s *Server) handlePhotos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get photos grouped by date
	grouped, err := s.db.GetPhotosByDate()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Convert to response format
	var dateGroups []DateGroup
	for date, photos := range grouped {
		var photoResponses []PhotoResponse
		for _, p := range photos {
			pr := PhotoResponse{
				ID:          p.ID,
				Filename:    p.Filename,
				Width:       p.Width,
				Height:      p.Height,
				CameraModel: p.CameraModel,
				Latitude:    p.Latitude,
				Longitude:   p.Longitude,
				ThumbURL:    fmt.Sprintf("/thumbs/%d", p.ID),
				PhotoURL:    fmt.Sprintf("/photo/%d", p.ID),
			}
			if p.TakenAt != nil {
				pr.TakenAt = p.TakenAt.Format("2006-01-02T15:04:05")
			}
			photoResponses = append(photoResponses, pr)
		}
		dateGroups = append(dateGroups, DateGroup{
			Date:   date,
			Photos: photoResponses,
		})
	}

	// Sort by date descending
	sort.Slice(dateGroups, func(i, j int) bool {
		return dateGroups[i].Date > dateGroups[j].Date
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dateGroups)
}

func (s *Server) handlePhoto(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract ID from path: /api/photos/123
	path := strings.TrimPrefix(r.URL.Path, "/api/photos/")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		http.Error(w, "Invalid photo ID", http.StatusBadRequest)
		return
	}

	photo, err := s.db.GetPhotoByID(id)
	if err != nil {
		http.Error(w, "Photo not found", http.StatusNotFound)
		return
	}

	pr := PhotoResponse{
		ID:          photo.ID,
		Filename:    photo.Filename,
		Width:       photo.Width,
		Height:      photo.Height,
		CameraModel: photo.CameraModel,
		Latitude:    photo.Latitude,
		Longitude:   photo.Longitude,
		ThumbURL:    fmt.Sprintf("/thumbs/%d", photo.ID),
		PhotoURL:    fmt.Sprintf("/photo/%d", photo.ID),
	}
	if photo.TakenAt != nil {
		pr.TakenAt = photo.TakenAt.Format("2006-01-02T15:04:05")
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pr)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	count, err := s.db.GetPhotoCount()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"totalPhotos": count,
	})
}

func (s *Server) handleThumbnail(w http.ResponseWriter, r *http.Request) {
	// Extract ID from path: /thumbs/123
	path := strings.TrimPrefix(r.URL.Path, "/thumbs/")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		http.Error(w, "Invalid photo ID", http.StatusBadRequest)
		return
	}

	photo, err := s.db.GetPhotoByID(id)
	if err != nil {
		http.Error(w, "Photo not found", http.StatusNotFound)
		return
	}

	thumbPath := scanner.GetThumbnailPath(s.thumbDir, photo.Path)
	http.ServeFile(w, r, thumbPath)
}

func (s *Server) handleOriginal(w http.ResponseWriter, r *http.Request) {
	// Extract ID from path: /photo/123
	path := strings.TrimPrefix(r.URL.Path, "/photo/")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		http.Error(w, "Invalid photo ID", http.StatusBadRequest)
		return
	}

	photo, err := s.db.GetPhotoByID(id)
	if err != nil {
		http.Error(w, "Photo not found", http.StatusNotFound)
		return
	}

	// Serve the original file
	http.ServeFile(w, r, photo.Path)
}
