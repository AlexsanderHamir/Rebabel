package registry

import (
	"fmt"

	"github.com/AlexsanderHamir/rebabel/internal/manifest"
)

// Downloader handles downloading and verifying block binaries
type Downloader struct {
	cacheDir string
}

// NewDownloader creates a new downloader
func NewDownloader(cacheDir string) *Downloader {
	return &Downloader{
		cacheDir: cacheDir,
	}
}

// DownloadBlock downloads a block binary and verifies its SHA256
func (d *Downloader) DownloadBlock(blockName, version string, m *manifest.Manifest) (string, error) {
	// TODO: Implement download with SHA256 verification
	// Returns path to cached binary
	return "", fmt.Errorf("not implemented")
}

// VerifySHA256 verifies the SHA256 checksum of a file
func VerifySHA256(filePath string, expectedHash string) error {
	// TODO: Implement SHA256 verification
	return fmt.Errorf("not implemented")
}
