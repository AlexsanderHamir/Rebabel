# Rebabel

A workflow orchestrator that runs steps as downloaded binaries following a standard input/output contract.

## Overview

Rebabel allows you to compose workflows from reusable blocks (executables) that communicate via JSON over stdin/stdout. Each block is downloaded from a registry (GitHub Releases), verified, cached, and executed in dependency order.

## Features

- **Block Contract**: Standard JSON input/output via stdin/stdout
- **Registry**: Download blocks from GitHub Releases with SHA256 verification
- **Workflow DAG**: Define workflows with step dependencies
- **Debuggable**: All inputs, outputs, and logs are persisted per run
- **Reliability**: Configurable timeouts, retries, and error handling

## Installation

```bash
go build -o rebabel ./cmd/rebabel
```

## Usage

```bash
rebabel run workflow.yaml --inputs inputs.json
```

## Project Structure

See [Designs/project-structure.md](Designs/project-structure.md) for detailed structure documentation.

## Development

```bash
# Build
make build

# Test
make test

# Run example
./rebabel run examples/workflow.yaml --inputs examples/inputs.json
```

## License

MIT
