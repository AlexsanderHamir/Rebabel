package registry

import (
	"fmt"
	"os"
	"path/filepath"
)

// Cache manages local block cache
type Cache struct {
	cacheDir string
}

// NewCache creates a new cache manager
func NewCache(cacheDir string) *Cache {
	return &Cache{
		cacheDir: cacheDir,
	}
}

// GetBlockPath returns the path to a cached block binary
func (c *Cache) GetBlockPath(blockName, version string) string {
	return filepath.Join(c.cacheDir, "blocks", fmt.Sprintf("%s@%s", blockName, version))
}

// HasBlock checks if a block is cached
func (c *Cache) HasBlock(blockName, version string) bool {
	path := c.GetBlockPath(blockName, version)
	_, err := os.Stat(path)
	return err == nil
}

// EnsureCacheDir creates the cache directory if it doesn't exist
func (c *Cache) EnsureCacheDir() error {
	return os.MkdirAll(c.cacheDir, 0755)
}
