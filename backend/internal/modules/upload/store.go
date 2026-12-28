package upload

import (
	"errors"
	"fmt"
	"mime"
	"net/http"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// UploadedFile persists uploaded media bytes directly in PostgreSQL so files
// are served dynamically from GET /uploads/*filepath without using a local
// ./uploads folder on container disk.
type UploadedFile struct {
	Path        string    `gorm:"type:varchar(500);primaryKey" json:"path"`
	ContentType string    `gorm:"type:varchar(120)" json:"content_type"`
	Data        []byte    `gorm:"type:bytea;not null" json:"-"`
	CreatedAt   time.Time `json:"created_at"`
}

func (UploadedFile) TableName() string {
	return "uploaded_files"
}

var (
	dbMu      sync.RWMutex
	defaultDB *gorm.DB
)

// SetDB configures the database used to persist and serve uploaded files.
func SetDB(db *gorm.DB) {
	dbMu.Lock()
	defer dbMu.Unlock()
	defaultDB = db
}

func getDB() *gorm.DB {
	dbMu.RLock()
	defer dbMu.RUnlock()
	return defaultDB
}

// cleanRelPath normalizes a relative upload path using forward slashes and
// returns "" for empty or traversal-like paths.
func cleanRelPath(raw string) string {
	cleaned := path.Clean("/" + strings.ReplaceAll(strings.TrimSpace(raw), "\\", "/"))
	rel := strings.TrimPrefix(cleaned, "/")
	if rel == "" || rel == "." || strings.HasPrefix(rel, "..") {
		return ""
	}
	return rel
}

// DetectContentType infers the MIME type from an explicit header, filename
// extension, or content bytes.
func DetectContentType(headerType, filename string, data []byte) string {
	ct := strings.TrimSpace(strings.Split(headerType, ";")[0])
	if ct != "" && ct != "application/octet-stream" {
		return ct
	}
	if ext := filepath.Ext(filename); ext != "" {
		if byExt := mime.TypeByExtension(ext); byExt != "" {
			return byExt
		}
	}
	if len(data) > 0 {
		return http.DetectContentType(data)
	}
	return "application/octet-stream"
}

// BuildURL builds the public URL for relPath using the incoming request's
// scheme and host (no hardcoded domain).
func BuildURL(c *gin.Context, relPath string) string {
	rel := cleanRelPath(relPath)
	if rel == "" {
		return ""
	}
	if c != nil && c.Request != nil && c.Request.Host != "" {
		scheme := "http"
		if c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https") {
			scheme = "https"
		}
		return fmt.Sprintf("%s://%s/uploads/%s", scheme, c.Request.Host, rel)
	}
	return "/uploads/" + rel
}

// NormalizeStoredUploadURLs strips any http(s)://<host>/uploads/<folder>/ or
// /uploads/<folder>/ prefix from rooms.image, room_photos.image_url, and
// facilities.icon so the DB stores only the filename.
func NormalizeStoredUploadURLs(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	updates := []string{
		`UPDATE rooms SET image = REGEXP_REPLACE(image, '^(https?://[^/]+)?/uploads/rooms/', '') WHERE image ~ '^(https?://[^/]+)?/uploads/rooms/'`,
		`UPDATE room_photos SET image_url = REGEXP_REPLACE(image_url, '^(https?://[^/]+)?/uploads/rooms/', '') WHERE image_url ~ '^(https?://[^/]+)?/uploads/rooms/'`,
		`UPDATE facilities SET icon = REGEXP_REPLACE(icon, '^(https?://[^/]+)?/uploads/facilities/', '') WHERE icon ~ '^(https?://[^/]+)?/uploads/facilities/'`,
	}
	for _, stmt := range updates {
		if err := db.Exec(stmt).Error; err != nil {
			return err
		}
	}
	return nil
}

// Save stores file bytes directly in the uploaded_files PostgreSQL table.
func Save(relPath, contentType string, data []byte) error {
	rel := cleanRelPath(relPath)
	if rel == "" {
		return errors.New("invalid upload path")
	}
	db := getDB()
	if db == nil {
		return errors.New("upload database is not initialized")
	}
	ct := DetectContentType(contentType, rel, data)
	rec := UploadedFile{
		Path:        rel,
		ContentType: ct,
		Data:        data,
		CreatedAt:   time.Now(),
	}
	return db.Clauses(clause.OnConflict{UpdateAll: true}).Create(&rec).Error
}

// ServeHandler serves files exclusively from the uploaded_files PostgreSQL table.
func ServeHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		rel := cleanRelPath(c.Param("filepath"))
		if rel == "" {
			c.Status(http.StatusNotFound)
			return
		}
		db := getDB()
		if db == nil {
			c.Status(http.StatusNotFound)
			return
		}

		var rec UploadedFile
		if err := db.Where("path = ?", rel).First(&rec).Error; err != nil || len(rec.Data) == 0 {
			c.Status(http.StatusNotFound)
			return
		}

		ct := DetectContentType(rec.ContentType, rel, rec.Data)
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
		if c.Request.Method == http.MethodHead {
			c.Header("Content-Type", ct)
			c.Status(http.StatusOK)
			return
		}
		c.Data(http.StatusOK, ct, rec.Data)
	}
}
