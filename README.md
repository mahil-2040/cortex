# Cortex

An intelligent MCP (Model Context Protocol) server that turns Claude into a context-aware task orchestrator.

## Project Structure

```
cortex/
├── cmd/server/main.go          # Entry point
├── internal/
│   ├── mcp/
│   │   ├── server.go           # MCP protocol handler
│   │   └── tools.go            # Tool definitions
│   ├── models/
│   │   └── task.go             # Task data structures
│   └── storage/
│       └── memory.go           # In-memory store
├── Dockerfile
├── go.mod
└── .gitignore
```

## Quick Start

```bash
go build -o cortex ./cmd/server
./cortex
```

## Docker

```bash
docker build -t cortex .
docker run cortex
```
