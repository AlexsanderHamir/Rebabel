package registry

import (
	"fmt"

	"github.com/AlexsanderHamir/rebabel/internal/manifest"
)

// Client handles communication with the block registry (GitHub Releases)
type Client struct {
	baseURL string
}

// NewClient creates a new registry client
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
	}
}

// FetchManifest downloads and returns the manifest for a block
func (c *Client) FetchManifest(blockName, version string) (*manifest.Manifest, error) {
	// TODO: Implement GitHub Releases manifest fetching
	return nil, fmt.Errorf("not implemented")
}
