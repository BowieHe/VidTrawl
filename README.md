# VidTrawl

Repo: `git@github.com:BowieHe/VidTrawl.git`

Local-first m3u8 downloader for macOS.

- **VidTrawl** — native menu bar app (MyGo / Go) that downloads and merges streams.
- **VidTrawl Sender** — Tampermonkey userscript that detects `.m3u8` on the page and sends it to the app.

The browser only does what it is good at (finding the stream); the app does the downloading, expanding and merging.

## How it works

```
Page (userscript)
  │  detects .m3u8
  │  POST http://127.0.0.1:17890/download
  ▼
VidTrawl.app
  ├─ local API: /health, /download, /status
  ├─ N_m3u8DL-RE (HLS/DASH/MSS, retries, track selection, mux)
  └─ ffmpeg -c copy (final container)
  ▼
~/Downloads
```

If the app is not running, the userscript opens `vidtrawl://open` to launch it and then retries the local API.

## Repo layout

```
vidtrawl/
  app/                          MyGo native app (Go)
  userscript/vidtrawl-sender.user.js
  README.md
```

## Status

- [x] Userscript sender (`userscript/vidtrawl-sender.user.js`)
- [x] MyGo app skeleton (tray + queue + native UI)
- [x] Local API (`/health`, `/download`, `/status`)
- [x] N_m3u8DL-RE invocation (auto-select + mux)
- [x] ffmpeg detection (reuses existing installs)
- [ ] Progress parsing / cancel
- [ ] ffmpeg download when missing
- [ ] DASH `.mpd` detection (later)

## Development

```sh
./scripts/fetch-engine.sh          # downloads N_m3u8DL-RE into app/bin (gitignored)
cd app
go tool mygo dev                   # run with live reload
go tool mygo build                 # package VidTrawl.app and .dmg
```

N_m3u8DL-RE is bundled into the app from `app/bin` (`resources` in `mygo.json`).
ffmpeg is detected from `VIDTRAWL_FFMPEG`, the existing `m3u8-merge`
`ffmpeg-static`, Homebrew, or `PATH`.

## Requirements

- macOS
- Go 1.27.3+ (MyGo)
- [N_m3u8DL-RE](https://github.com/nilaoda/N_m3u8DL-RE) (download engine)
- ffmpeg (final mux)

## Local API

Base: `http://127.0.0.1:17890`

| Method | Path | Body | Response |
|---|---|---|---|
| GET | `/health` | — | `{"ok":true,"app":"VidTrawl"}` |
| POST | `/download` | `{"url","referer","origin","ua","cookie","title"}` | `{"ok":true,"id":"..."}` or `409` if duplicate |
| GET | `/status` | — | `{"ok":true,"tasks":[...]}` |

## Userscript

Install `userscript/vidtrawl-sender.user.js` in Tampermonkey. It only detects `.m3u8` for now.

## Deep link

`vidtrawl://open` launches the app. The userscript uses it only as a fallback when the local API is unreachable.

## License

MIT
