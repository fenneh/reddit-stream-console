# reddit-stream-console

[![build](https://github.com/fenneh/reddit-stream-console/actions/workflows/build.yml/badge.svg)](https://github.com/fenneh/reddit-stream-console/actions/workflows/build.yml)
[![release](https://img.shields.io/github/v/release/fenneh/reddit-stream-console)](https://github.com/fenneh/reddit-stream-console/releases/latest)
[![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![license](https://img.shields.io/github/license/fenneh/reddit-stream-console)](LICENSE)

A terminal viewer for live Reddit comment threads, written in Go with [tview](https://github.com/rivo/tview). Like reddit-stream.com, except it sits in your terminal.

It polls every 10 seconds, indents replies under their parents, lets you filter by author or text as comments roll in, and splits into two panes if you want to watch a couple of threads at once.

![Screenshot](docs/screenshot.png)

## Install

Prebuilt binaries for Linux, macOS, and Windows are on the [Releases](https://github.com/fenneh/reddit-stream-console/releases) page.

If you'd rather build from source (needs Go 1.24+):

```bash
git clone https://github.com/fenneh/reddit-stream-console && cd reddit-stream-console/go
go build -o bin/reddit-stream-console ./cmd/reddit-stream-console
./bin/reddit-stream-console
```

There's also a `go/Dockerfile` if you want to build it in a container from the repo root:

```bash
docker build -f go/Dockerfile -t reddit-stream-console .
```

## Reddit API credentials

Reddit stopped allowing unauthenticated requests to the old `www.reddit.com/*.json` endpoints, so the app talks to `oauth.reddit.com` instead. You'll need your own free app credentials:

1. Go to [reddit.com/prefs/apps](https://www.reddit.com/prefs/apps) and click "create app".
2. Pick "installed app" (no secret needed) or "script" (if you already have one with a secret).
3. Copy `.env.example` to `.env` and set `REDDIT_CLIENT_ID` (plus `REDDIT_CLIENT_SECRET` if you're using a script app). `REDDIT_USER_AGENT` is optional and has a default if you leave it blank.

Shell environment variables take precedence over `.env`.

## Controls

| Key | Action |
|-----|--------|
| `j` / `k` or Up / Down | Move selection / scroll |
| `Enter` | Select item or open thread |
| `/` | Live filter comments by author or body (single pane) |
| `r` | Refresh comments now |
| `h` / `v` | Split view horizontally (top/bottom) or vertically (side by side) |
| `Tab` | Switch active pane in split mode |
| `t` | Cycle colour theme (saved to `app_config.json`) |
| `Esc` | Go back (or step back / close split mode) |
| `q` | Quit |

Scroll up to read older comments and auto-refresh will hold your place. Sit at the bottom and it keeps following new comments as they arrive.

## Configuration

Without any config files, the menu comes with built-in defaults: `/r/soccer` match and post-match threads, `/r/FantasyPL` rant threads, `/r/nfl` game and post-game threads, plus an option to paste any Reddit thread URL.

To change what appears in the menu, add a `config/menu_config.json` file (see [`config/menu_config.json`](config/menu_config.json) for the format).

Relative config files (`.env`, `config/menu_config.json`, and `config/app_config.json`) are looked up in this order:

1. `~/.reddit-stream-console/` (`%USERPROFILE%\.reddit-stream-console\` on Windows)
2. Same directory as the executable
3. One directory above the executable
4. Two directories above the executable

### Themes

Press `t` anywhere in the app to cycle through the bundled themes, or set `theme` in `config/app_config.json`:

```json
{
    "debug_logging": false,
    "theme": "catppuccin-mocha"
}
```

Bundled themes: `default`, `catppuccin-mocha`, `catppuccin-macchiato`, `catppuccin-frappe`, `catppuccin-latte`, `dracula`, `nord`, `gruvbox-dark`, and `tokyo-night`. An empty or unknown name falls back to `default`.

If the colours look flat or identical between themes, your terminal probably isn't advertising 24-bit colour. Run `./reddit-stream-console --diag` to see which config files were found and check your terminal env vars (usually `COLORTERM=truecolor` sorts it out).

## Docs & links

- [`llms.txt`](llms.txt) - compact reference for CLI flags, env vars, config schemas, and caveats
- [`AGENTS.md`](AGENTS.md) - repo layout, gotchas, and Go dev commands for coding agents working in here

MIT licensed. See [LICENSE](LICENSE).
