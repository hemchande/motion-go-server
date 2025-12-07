package services

import (
	"crypto/md5"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"gymnastics-go-server/internal/config"
)

type CacheService struct {
	cacheDir     string
	maxCacheSize int64
	config       *config.Config
}

func NewCacheService(cfg *config.Config) *CacheService {
	cacheDir := "../video_cache"
	if cfg.Video.OutputDir != "" {
		cacheDir = filepath.Join(cfg.Video.OutputDir, "cache")
	}

	// Create cache directory if it doesn't exist
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		log.Printf("⚠️ Failed to create cache directory: %v", err)
	}

	return &CacheService{
		cacheDir:     cacheDir,
		maxCacheSize: 10 * 1024 * 1024 * 1024, // 10GB default
		config:       cfg,
	}
}

// GetCachePath returns the local cache path for a video
func (cs *CacheService) GetCachePath(videoFilename string) string {
	// Use MD5 hash to avoid filename conflicts
	hash := md5.Sum([]byte(videoFilename))
	hashStr := fmt.Sprintf("%x", hash)
	return filepath.Join(cs.cacheDir, hashStr+"_"+videoFilename)
}

// IsCached checks if a video is cached locally
func (cs *CacheService) IsCached(videoFilename string) bool {
	cachePath := cs.GetCachePath(videoFilename)
	_, err := os.Stat(cachePath)
	return err == nil
}

// GetCachedVideo returns the cached video file path
func (cs *CacheService) GetCachedVideo(videoFilename string) (string, error) {
	cachePath := cs.GetCachePath(videoFilename)
	if _, err := os.Stat(cachePath); os.IsNotExist(err) {
		return "", fmt.Errorf("video not cached: %s", videoFilename)
	}
	return cachePath, nil
}

// CacheVideo stores a video in the local cache
func (cs *CacheService) CacheVideo(videoFilename string, data []byte) error {
	cachePath := cs.GetCachePath(videoFilename)

	// Check cache size before adding
	if err := cs.checkCacheSize(len(data)); err != nil {
		log.Printf("⚠️ Cache size limit reached, cleaning up: %v", err)
		cs.cleanupCache()
	}

	// Write to cache
	if err := os.WriteFile(cachePath, data, 0644); err != nil {
		return fmt.Errorf("failed to cache video: %w", err)
	}

	log.Printf("📁 Cached video: %s (%d bytes)", videoFilename, len(data))
	return nil
}

// CacheVideoFromReader stores a video from an io.Reader
func (cs *CacheService) CacheVideoFromReader(videoFilename string, reader io.Reader) error {
	cachePath := cs.GetCachePath(videoFilename)

	// Create file
	file, err := os.Create(cachePath)
	if err != nil {
		return fmt.Errorf("failed to create cache file: %w", err)
	}
	defer file.Close()

	// Copy data
	written, err := io.Copy(file, reader)
	if err != nil {
		os.Remove(cachePath) // Clean up on error
		return fmt.Errorf("failed to cache video: %w", err)
	}

	log.Printf("📁 Cached video: %s (%d bytes)", videoFilename, written)
	return nil
}

// checkCacheSize checks if adding new data would exceed cache limit
func (cs *CacheService) checkCacheSize(newDataSize int) error {
	currentSize, err := cs.getCacheSize()
	if err != nil {
		return err
	}

	if currentSize+int64(newDataSize) > cs.maxCacheSize {
		return fmt.Errorf("cache size limit would be exceeded")
	}

	return nil
}

// getCacheSize returns the current cache size in bytes
func (cs *CacheService) getCacheSize() (int64, error) {
	var size int64
	err := filepath.Walk(cs.cacheDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size, err
}

// cleanupCache removes old files to make space
func (cs *CacheService) cleanupCache() {
	// Get all files with their modification times
	type fileInfo struct {
		path    string
		modTime time.Time
		size    int64
	}

	var files []fileInfo
	filepath.Walk(cs.cacheDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		files = append(files, fileInfo{
			path:    path,
			modTime: info.ModTime(),
			size:    info.Size(),
		})
		return nil
	})

	// Sort by modification time (oldest first)
	for i := 0; i < len(files)-1; i++ {
		for j := i + 1; j < len(files); j++ {
			if files[i].modTime.After(files[j].modTime) {
				files[i], files[j] = files[j], files[i]
			}
		}
	}

	// Remove oldest files until we're under 80% of limit
	targetSize := int64(float64(cs.maxCacheSize) * 0.8)
	currentSize, _ := cs.getCacheSize()

	for _, file := range files {
		if currentSize <= targetSize {
			break
		}
		if err := os.Remove(file.path); err == nil {
			currentSize -= file.size
			log.Printf("🗑️ Removed old cache file: %s", filepath.Base(file.path))
		}
	}
}

// GetCacheStats returns cache statistics
func (cs *CacheService) GetCacheStats() map[string]interface{} {
	size, _ := cs.getCacheSize()

	var fileCount int
	filepath.Walk(cs.cacheDir, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			fileCount++
		}
		return nil
	})

	return map[string]interface{}{
		"cache_dir":     cs.cacheDir,
		"size_bytes":    size,
		"size_mb":       float64(size) / (1024 * 1024),
		"file_count":    fileCount,
		"max_size_mb":   float64(cs.maxCacheSize) / (1024 * 1024),
		"usage_percent": float64(size) / float64(cs.maxCacheSize) * 100,
	}
}












