# Go Project Structure for Rebabel MVP

## Directory Organization

```
rebabel/
├── cmd/
│   └── rebabel/
│       └── main.go                 # CLI entry point
│
├── internal/
│   ├── registry/
│   │   ├── client.go               # GitHub Releases client
│   │   ├── downloader.go          # Download & verify binaries
│   │   └── cache.go               # Local cache management
│   │
│   ├── workflow/
│   │   ├── parser.go              # YAML workflow parsing
│   │   ├── dag.go                 # Dependency graph (topological sort)
│   │   ├── resolver.go            # Resolve block@version references
│   │   └── types.go               # Workflow structs
│   │
│   ├── executor/
│   │   ├── engine.go              # Main execution engine
│   │   ├── block.go               # Block execution (stdin/stdout/stderr)
│   │   ├── retry.go               # Retry logic
│   │   └── timeout.go             # Timeout handling
│   │
│   ├── storage/
│   │   ├── runs.go                # Run directory management
│   │   └── paths.go               # Path utilities
│   │
│   ├── manifest/
│   │   ├── parser.go              # manifest.json parsing
│   │   └── types.go               # Manifest structs
│   │
│   └── cli/
│       ├── commands.go            # CLI command handlers
│       └── flags.go               # Flag parsing
│
├── pkg/
│   └── contract/                  # Public contract types (if needed)
│       └── block.go               # Block I/O contract definitions
│
├── examples/
│   ├── workflow.yaml              # Example workflow
│   └── inputs.json                # Example inputs
│
├── testdata/
│   └── workflows/                 # Test workflows
│
├── runs/                          # Runtime directory (gitignored)
│   └── <run_id>/
│       └── steps/
│           └── <step_id>/
│               ├── input.json
│               ├── output.json
│               ├── stderr.log
│               └── meta.json
│
├── cache/                         # Block cache (gitignored)
│   └── blocks/
│       └── <name>@<version>/
│           ├── manifest.json
│           └── <binary>
│
├── go.mod
├── go.sum
├── .gitignore
├── README.md
└── Makefile                       # Build/test commands
```

## Key Design Decisions

### 1. **cmd/rebabel/**
- Single CLI entry point
- Minimal code, delegates to `internal/cli`

### 2. **internal/** (private application code)
- **registry/**: Handles GitHub Releases, downloads, SHA256 verification, caching
- **workflow/**: Parses YAML, builds DAG, resolves dependencies
- **executor/**: Runs blocks, handles retries/timeouts
- **storage/**: Manages `runs/` directory structure
- **manifest/**: Parses block metadata
- **cli/**: Command-line interface logic

### 3. **pkg/** (optional, for future extensibility)
- Public APIs if blocks need to import Go types
- Contract definitions for block I/O

### 4. **runs/** and **cache/**
- Runtime directories, gitignored
- Created at runtime

### 5. **examples/** and **testdata/**
- Example workflows for users
- Test workflows for unit tests

## Module Structure

```go
// go.mod
module github.com/yourorg/rebabel

go 1.21
```

## Import Paths Example

```go
import (
    "github.com/yourorg/rebabel/internal/registry"
    "github.com/yourorg/rebabel/internal/workflow"
    "github.com/yourorg/rebabel/internal/executor"
)
```

## Alternative: Flatter Structure (Simpler MVP)

If you prefer a simpler structure for MVP:

```
rebabel/
├── cmd/
│   └── rebabel/
│       └── main.go
├── registry.go
├── workflow.go
├── executor.go
├── storage.go
├── manifest.go
├── cli.go
├── go.mod
└── README.md
```

**Recommendation**: Start with the structured approach (`internal/`) as it scales better and keeps concerns separated, even for MVP.
