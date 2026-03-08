# hotreload

A production-grade hot-reload CLI for Go — watches your project for code changes and automatically rebuilds and restarts your server.

## Quick Start

```bash
# 1. Install Go 1.21+ from https://go.dev/dl/

# 2. Clone and build
git clone https://github.com/ssrivarsha06/hotreload.git
cd hotreload
go mod tidy
make build

# 3. Run the demo (watches testserver/, auto-restarts on changes)
make demo

# 4. In another terminal, test it
curl http://localhost:8080/
curl http://localhost:8080/health

# 5. Edit testserver/cmd/server/main.go — change the version constant
# Watch the terminal — it rebuilds and restarts in under 2 seconds!
```

## Usage

```bash
hotreload --root <dir> --build "<build-cmd>" --exec "<run-cmd>"
```

### Example

```bash
hotreload \
  --root    ./myproject \
  --build   "go build -o ./bin/server ./cmd/server" \
  --exec    "./bin/server"
```

## Run Tests

```bash
make test
```

## Project Structure

```
hotreload/
├── cmd/hotreload/main.go          ← CLI entry point
├── internal/
│   ├── watcher/                   ← Recursive file watching (+ tests)
│   ├── builder/                   ← Build runner, cancels stale builds
│   ├── runner/                    ← Server process manager (+ tests)
│   ├── debounce/                  ← Coalesces rapid save events (+ tests)
│   └── filter/                    ← Ignores .git, swap files, etc. (+ tests)
├── testserver/cmd/server/main.go  ← Demo HTTP server
├── go.mod / go.sum
└── Makefile
```

## How Every Problem Is Solved

| Problem | Solution |
|---|---|
| Editors save via temp+rename | Watches Create/Rename/Write/Remove events |
| Rapid saves (vim writes 3+ events) | 150ms debouncer coalesces into one rebuild |
| Build in-progress on new change | cancelBuild context — old build cancelled |
| Server won't die on SIGTERM | SIGTERM → wait 3s → SIGKILL fallback |
| Child processes hold the port | Setpgid=true + kill(-pgid) kills whole process group |
| Crash loop | Detects exit within 2s, backs off exponentially |
| Logs buffered | cmd.Stdout = os.Stdout — zero buffering |
| New folders not watched | On directory Create, recursively adds subtree |
| OS file descriptor limits | Watch failures are logged, not fatal |
| .git and temp files triggering rebuilds | filter.go blocks .git, node_modules, .swp, ~ files |
