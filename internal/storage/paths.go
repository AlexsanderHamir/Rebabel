package storage

import (
	"path/filepath"
)

// GetRunsDir returns the runs directory path
func GetRunsDir(baseDir string) string {
	return filepath.Join(baseDir, "runs")
}

// GetCacheDir returns the cache directory path
func GetCacheDir(baseDir string) string {
	return filepath.Join(baseDir, "cache")
}
