package manifest

// Manifest represents block metadata from manifest.json
type Manifest struct {
	Name       string            `json:"name"`
	Version    string            `json:"version"`
	TimeoutMs  int               `json:"timeout_ms"`
	Retryable  bool              `json:"retryable"`
	MaxRetries int               `json:"max_retries"`
	Binaries   map[string]Binary `json:"binaries"` // OS/arch -> binary info
}

// Binary contains information about a binary for a specific OS/arch
type Binary struct {
	URL      string `json:"url"`
	SHA256   string `json:"sha256"`
	Filename string `json:"filename"`
}
