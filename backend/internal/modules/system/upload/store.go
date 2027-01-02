package upload

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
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

// ResolvePublicURL turns a bare filename stored in the DB (e.g.
// "room_123.webp") or a legacy "/uploads/..." path into a public URL using the
// incoming request's scheme and host. Full URLs, data URIs, and blob URIs are
// returned unchanged.
func ResolvePublicURL(c *gin.Context, folder, raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "data:") ||
		strings.HasPrefix(lower, "blob:") {
		return trimmed
	}
	normalized := strings.ReplaceAll(trimmed, "\\", "/")
	switch {
	case strings.HasPrefix(normalized, "/uploads/"):
		return BuildURL(c, strings.TrimPrefix(normalized, "/uploads/"))
	case strings.HasPrefix(normalized, "uploads/"):
		return BuildURL(c, strings.TrimPrefix(normalized, "uploads/"))
	case strings.Contains(normalized, "/"):
		return BuildURL(c, normalized)
	default:
		return BuildURL(c, path.Join(folder, normalized))
	}
}

// ResolveFacilityIconURL formats uploaded facility icon filenames (e.g.
// "facility_123_pool.svg") and "/uploads/..." paths into public URLs while
// leaving icon library names (e.g. "Wifi", "AC", "Sparkles") untouched.
func ResolveFacilityIconURL(c *gin.Context, raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "data:") ||
		strings.HasPrefix(lower, "blob:") {
		return trimmed
	}
	normalized := strings.ReplaceAll(trimmed, "\\", "/")
	if strings.HasPrefix(normalized, "/uploads/") ||
		strings.HasPrefix(normalized, "uploads/") ||
		strings.HasPrefix(normalized, "facility_") {
		return ResolvePublicURL(c, "facilities", normalized)
	}
	return trimmed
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

// ImportExistingFromDisk imports any existing image files under ./uploads/ into
// the uploaded_files PostgreSQL table without overwriting rows already in DB.
// It does nothing when ./uploads does not exist.
func ImportExistingFromDisk(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	baseDir, err := filepath.Abs("uploads")
	if err != nil {
		return nil
	}
	if _, err := os.Stat(baseDir); err != nil {
		return nil
	}
	return filepath.WalkDir(baseDir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return nil
		}
		relFS, err := filepath.Rel(baseDir, p)
		if err != nil {
			return nil
		}
		rel := cleanRelPath(filepath.ToSlash(relFS))
		if rel == "" {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil || len(data) == 0 {
			return nil
		}
		rec := UploadedFile{
			Path:        rel,
			ContentType: DetectContentType("", rel, data),
			Data:        data,
			CreatedAt:   time.Now(),
		}
		return db.Clauses(clause.OnConflict{DoNothing: true}).Create(&rec).Error
	})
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

// BulkUploadItem describes a single file stored via BulkUploadHandler.
type BulkUploadItem struct {
	Path        string `json:"path"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int    `json:"size"`
	URL         string `json:"url"`
}

func resolveBulkUploadPath(folder string, hdr *multipart.FileHeader, override string) string {
	target := strings.TrimSpace(override)
	if target != "" {
		normalized := strings.ReplaceAll(target, "\\", "/")
		switch {
		case strings.HasPrefix(normalized, "/uploads/"):
			return cleanRelPath(strings.TrimPrefix(normalized, "/uploads/"))
		case strings.HasPrefix(normalized, "uploads/"):
			return cleanRelPath(strings.TrimPrefix(normalized, "uploads/"))
		case strings.Contains(normalized, "/"):
			return cleanRelPath(normalized)
		default:
			return cleanRelPath(path.Join(folder, normalized))
		}
	}
	base := strings.TrimSpace(filepath.Base(strings.ReplaceAll(hdr.Filename, "\\", "/")))
	if base == "" || base == "." || base == "/" {
		return ""
	}
	return cleanRelPath(path.Join(folder, base))
}

// BulkUploadHandler force-inserts (upserts) multipart files directly into the
// uploaded_files table using their exact filename (or optional aligned "paths"
// form field) without modifying rooms, room_photos, or facilities rows.
func BulkUploadHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		form, err := c.MultipartForm()
		if err != nil || form == nil || form.File == nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "multipart/form-data with files is required"})
			return
		}

		folderRaw := strings.TrimSpace(c.Query("folder"))
		if folderRaw == "" && form.Value != nil {
			if vals := form.Value["folder"]; len(vals) > 0 {
				folderRaw = strings.TrimSpace(vals[0])
			}
		}
		if folderRaw == "" {
			folderRaw = "rooms"
		}
		folderRaw = strings.TrimPrefix(strings.ReplaceAll(folderRaw, "\\", "/"), "/")
		folderRaw = strings.TrimPrefix(folderRaw, "uploads/")
		folder := cleanRelPath(folderRaw)
		if folder == "" {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid folder"})
			return
		}

		var headers []*multipart.FileHeader
		for _, key := range []string{"files", "file", "images", "photos"} {
			if list, ok := form.File[key]; ok && len(list) > 0 {
				headers = append(headers, list...)
			}
		}
		if len(headers) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "no files provided (use field 'files', 'file', 'images', or 'photos')"})
			return
		}

		var overrides []string
		if form.Value != nil {
			for _, key := range []string{"paths", "paths[]"} {
				if vals, ok := form.Value[key]; ok && len(vals) > 0 {
					overrides = vals
					break
				}
			}
		}

		uploaded := make([]BulkUploadItem, 0, len(headers))
		var errs []string
		for i, hdr := range headers {
			override := ""
			if i < len(overrides) {
				override = overrides[i]
			}
			rel := resolveBulkUploadPath(folder, hdr, override)
			if rel == "" {
				errs = append(errs, fmt.Sprintf("%s: invalid target path", hdr.Filename))
				continue
			}
			src, err := hdr.Open()
			if err != nil {
				errs = append(errs, fmt.Sprintf("%s: %v", hdr.Filename, err))
				continue
			}
			data, readErr := io.ReadAll(src)
			_ = src.Close()
			if readErr != nil {
				errs = append(errs, fmt.Sprintf("%s: %v", hdr.Filename, readErr))
				continue
			}
			if len(data) == 0 {
				errs = append(errs, fmt.Sprintf("%s: empty file", hdr.Filename))
				continue
			}
			ct := DetectContentType(hdr.Header.Get("Content-Type"), rel, data)
			if err := Save(rel, ct, data); err != nil {
				errs = append(errs, fmt.Sprintf("%s: %v", hdr.Filename, err))
				continue
			}
			uploaded = append(uploaded, BulkUploadItem{
				Path:        rel,
				Filename:    path.Base(rel),
				ContentType: ct,
				Size:        len(data),
				URL:         BuildURL(c, rel),
			})
		}

		if len(uploaded) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "failed to upload files",
				"errors":  errs,
			})
			return
		}
		c.JSON(http.StatusCreated, gin.H{
			"success": true,
			"message": fmt.Sprintf("%d file(s) uploaded to uploaded_files", len(uploaded)),
			"data": gin.H{
				"uploaded_count": len(uploaded),
				"files":          uploaded,
				"errors":         errs,
			},
		})
	}
}
