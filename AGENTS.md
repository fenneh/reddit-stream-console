# AGENTS.md

Guide for coding agents working in the `reddit-stream-console` repository.
For CLI usage, config schemas, and environment variables, see `llms.txt`.

## Dev commands

The active Go module lives in `go/`. Run Go commands from there:

```bash
cd go
gofmt -l ./cmd ./internal        # must output nothing (fix with: gofmt -w ./cmd ./internal)
go vet ./...
go test ./...
go build -o bin/reddit-stream-console ./cmd/reddit-stream-console
```

Docker build runs from the repository root:

```bash
docker build -f go/Dockerfile -t reddit-stream-console .
```

All tests run completely offline without Reddit credentials: `internal/reddit/client_test.go` uses `httptest.Server` with pre-seeded OAuth tokens, and `internal/config/config_test.go` isolates `HOME` with `t.TempDir()`.

CI (`.github/workflows/build.yml`) runs `gofmt -l ./cmd ./internal`, `go vet ./...`, `go test ./...`, and cross-OS builds (Linux, macOS, Windows) from `working-directory: go`. Note that `go/go.mod` specifies `go 1.24.0` while the workflow files currently pin `go-version: "1.22"` (Go's toolchain upgrade handles it, or update the workflow if changing Go version requirements).

## Repository layout

```text
config/
  app_config.json                # Default app config template (debug_logging, theme)
  menu_config.json               # Example menu config matching DefaultMenuConfig()
docs/
  screenshot.png                 # Go TUI screenshot used in README.md
  screenshot-python.png          # Legacy Python screenshot
go/
  go.mod                         # Module github.com/fenneh/reddit-stream-console (Go 1.24)
  Dockerfile                     # Multi-stage image (build context: repo root)
  build.sh / build.ps1           # Local build helper scripts
  cmd/reddit-stream-console/
    main.go                      # Entrypoint, --diag mode, .env + config loading
    icon.ico / icon.png          # Windows app icon
    versioninfo.json             # Windows goversioninfo metadata
  internal/
    app/
      tview_app.go               # TviewApp, pages, key routing, theme switching, update check
      comments.go                # Comment loading, 10s auto-refresh, tree building, word wrap
      pane.go                    # CommentPane state and per-pane auto-refresh ticker
      split_pane.go              # Horizontal/vertical split layout and pane navigation
      *_test.go                  # Unit tests for comments, panes, key routing, semver compare
    config/
      config.go                  # AppConfig, MenuConfig, search path resolution, SaveTheme
      env.go                     # .env loader (non-overwriting)
      *_test.go
    reddit/
      client.go                  # OAuth token client, FetchComments, FindThreads, ThreadFromURL
      models.go                  # Thread, Comment, ThreadQuery, Reddit listing structs
      client_test.go
    theme/
      theme.go                   # 9 built-in colour palettes + Lookup/Get/Names
      theme_test.go
python/                          # Legacy Textual/asyncpraw prototype (not built by CI)
```

## Critical invariants

1. **Reddit OAuth and `raw_json=1` (`go/internal/reddit/client.go`)**:
   - `NewClient` requires a non-empty `clientID`. When `clientSecret == ""` (installed app), `ensureToken()` MUST use `grant_type=https://oauth.reddit.com/grants/installed_client` with `device_id=reddit-stream-console`; when `clientSecret != ""` (script app), it uses `grant_type=client_credentials`.
   - Token caching is guarded by `tokenMu` with a 30-second expiry buffer.
   - Both `FetchComments` and `FindThreads` MUST include `raw_json=1` so Reddit does not HTML-escape titles and comment bodies.
   - `FindThreads` closes `resp.Body` on each loop iteration (do not defer inside the loop) and returns early once a flair yields matching threads.
2. **Auto-refresh cancellation and scroll preservation (`go/internal/app/comments.go`, `pane.go`)**:
   - `stopAutoRefresh()` on both `TviewApp` and `CommentPane` MUST cancel goroutines by closing `stopRefresh` and setting it to `nil`. Do not switch to a non-blocking channel send, which gets dropped when the goroutine is mid-tick and leaks tickers. Keep `stopAutoRefresh()` idempotent.
   - `loadComments(follow bool)` only calls `ScrollToEnd()` when `follow == true` (initial open). Refresh calls pass `follow = false` so scrolled-up readers keep their scroll position while readers at the bottom stay pinned.
3. **Split-mode key routing (`go/internal/app/tview_app.go`, `split_pane.go`)**:
   - Single-pane bindings (`/`, `h`, `v`, single-pane `r`) MUST stay gated on `!ta.splitMode` so they do not alter single-pane state during split view.
   - Do not intercept rune keys when `pageName == "url"` or `ta.filterActive` (only `Esc` exits those input modes).
   - `url_input` items are intentionally ignored in split mode (`paneSelectMenuItem`).
4. **Config and `.env` resolution (`go/internal/config/config.go`, `env.go`)**:
   - Relative config paths search `~/.reddit-stream-console` (`%USERPROFILE%\.reddit-stream-console` on Windows), executable dir, `exe/..`, and `exe/../..` in that order.
   - `LoadDotEnv` MUST NOT overwrite environment variables already present in `os.LookupEnv`.
   - `SaveTheme` writes back to the first resolved `config/app_config.json` while preserving other fields (such as `debug_logging`), or creates `~/.reddit-stream-console/config/app_config.json` if none exists.
5. **Terminal background and live re-theming (`go/internal/app/tview_app.go`, `internal/theme/theme.go`)**:
   - `init()` sets `tview.Styles.*BackgroundColor` to `tcell.ColorDefault` so the UI inherits the terminal's actual background.
   - `applyTheme()` must update all stateful primitives (`header`, `statusBar`, `commentsView`, `menuFlex`, `threadFlex`, `urlInnerFlex`, input fields) plus `primaryPane` and `secondaryPane`, then re-render dynamic text views.
6. **Docker build context (`go/Dockerfile`)**:
   - `go/Dockerfile` copies `go/`, `config/`, and `.env.example`, so builds must use the repository root as context.

## Style and conventions

- Go 1.24, formatted with `gofmt`, passing `go vet ./...`.
- Keep all unit tests deterministic and offline (`httptest.Server`, `t.TempDir()`, `t.Setenv`).
- Releases: `internal/app.Version` defaults to `"dev"` (which skips the background GitHub release check). Pushing a `v*` tag triggers `.github/workflows/release.yml`, injecting `Version` via `-ldflags "-X github.com/fenneh/reddit-stream-console/internal/app.Version=..."` and publishing `linux/amd64`, `darwin/amd64`, `darwin/arm64`, and `windows/amd64` binaries (Windows builds embed `versioninfo.json` and `icon.ico` via `goversioninfo`).
