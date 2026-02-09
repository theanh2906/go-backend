package services

import (
	"archive/zip"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"

	"github.com/theanh2906/go-backend/internal/config"
)

type FileService struct {
	uploadDir string
	maxSize   int64
	maxFiles  int
	firebase  *FirebaseService
}

type FileInfo struct {
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	Path        string `json:"path"`
	ContentType string `json:"contentType"`
	URL         string `json:"url,omitempty"`
}

func NewFileService(cfg *config.Config, firebase *FirebaseService) *FileService {
	// Ensure upload directory exists
	os.MkdirAll(cfg.UploadDir, 0755)

	return &FileService{
		uploadDir: cfg.UploadDir,
		maxSize:   cfg.MaxUploadSize,
		maxFiles:  cfg.MaxFilesPerUpload,
		firebase:  firebase,
	}
}

// SaveFile saves an uploaded file to the upload directory
func (s *FileService) SaveFile(filename string, content io.Reader) (*FileInfo, error) {
	filePath := filepath.Join(s.uploadDir, filename)

	file, err := os.Create(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	size, err := io.Copy(file, content)
	if err != nil {
		return nil, err
	}

	contentType := mime.TypeByExtension(filepath.Ext(filename))
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	return &FileInfo{
		Name:        filename,
		Size:        size,
		Path:        filePath,
		ContentType: contentType,
	}, nil
}

// GetFile retrieves a file from the upload directory
func (s *FileService) GetFile(filename string) (*os.File, *FileInfo, error) {
	filePath := filepath.Join(s.uploadDir, filename)

	file, err := os.Open(filePath)
	if err != nil {
		return nil, nil, err
	}

	stat, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, nil, err
	}

	contentType := mime.TypeByExtension(filepath.Ext(filename))
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	info := &FileInfo{
		Name:        filename,
		Size:        stat.Size(),
		Path:        filePath,
		ContentType: contentType,
	}

	return file, info, nil
}

// DeleteFile deletes a file from the upload directory
func (s *FileService) DeleteFile(filename string) error {
	filePath := filepath.Join(s.uploadDir, filename)
	return os.Remove(filePath)
}

// ListFiles lists all files in the upload directory
func (s *FileService) ListFiles() ([]FileInfo, error) {
	files, err := os.ReadDir(s.uploadDir)
	if err != nil {
		return nil, err
	}

	var fileInfos []FileInfo
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		info, err := file.Info()
		if err != nil {
			continue
		}

		contentType := mime.TypeByExtension(filepath.Ext(file.Name()))
		if contentType == "" {
			contentType = "application/octet-stream"
		}

		fileInfos = append(fileInfos, FileInfo{
			Name:        file.Name(),
			Size:        info.Size(),
			ContentType: contentType,
		})
	}

	return fileInfos, nil
}

// CreateZip creates a ZIP archive from a directory
func (s *FileService) CreateZip(sourceDir, zipFilename string) (string, error) {
	zipPath := filepath.Join(s.uploadDir, zipFilename)

	zipFile, err := os.Create(zipPath)
	if err != nil {
		return "", err
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	err = filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		relPath, err := filepath.Rel(sourceDir, path)
		if err != nil {
			return err
		}

		zipEntry, err := zipWriter.Create(relPath)
		if err != nil {
			return err
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = io.Copy(zipEntry, file)
		return err
	})

	if err != nil {
		return "", err
	}

	return zipPath, nil
}

// FormatBytes formats bytes to human-readable format
func (s *FileService) FormatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}

	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	units := []string{"KB", "MB", "GB", "TB"}
	return fmt.Sprintf("%.1f %s", float64(bytes)/float64(div), units[exp])
}

// GetMimeType returns MIME type for a file extension
func (s *FileService) GetMimeType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))

	mimeTypes := map[string]string{
		".txt":  "text/plain",
		".html": "text/html",
		".css":  "text/css",
		".js":   "application/javascript",
		".json": "application/json",
		".xml":  "application/xml",
		".pdf":  "application/pdf",
		".zip":  "application/zip",
		".tar":  "application/x-tar",
		".gz":   "application/gzip",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".gif":  "image/gif",
		".svg":  "image/svg+xml",
		".webp": "image/webp",
		".mp3":  "audio/mpeg",
		".mp4":  "video/mp4",
		".avi":  "video/x-msvideo",
		".mov":  "video/quicktime",
		".doc":  "application/msword",
		".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		".xls":  "application/vnd.ms-excel",
		".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		".ppt":  "application/vnd.ms-powerpoint",
		".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	}

	if mimeType, ok := mimeTypes[ext]; ok {
		return mimeType
	}

	return "application/octet-stream"
}

// Close closes file service
func (s *FileService) Close() error {
	// No persistent connections to close
	return nil
}
