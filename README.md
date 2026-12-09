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
  └─ ffmpeg -c copy (final MP4, also converts leftover TS tracks)
  ▼
~/Downloads
```

If the app is not running, the userscript opens `vidtrawl://open` to launch it and then retries the local API.

Downloads are named from the page title plus a task suffix, so outputs are
readable and concurrent downloads never collide.

## Window and controls

- A compact 400px window: paste a link, press 下载, and the download stacks below.
- Up to five rows are visible; more rows scroll inside the same window.
- Each row shows a progress bar, speed, ETA, segments, size and actions:
  - 暂停 / 继续 keeps partial segments and resumes them.
  - 取消 stops the engine.
  - 重试 reuses the same save name, so downloaded segments are skipped.
- All switches live in the separate 设置 window.

## Merge to MP4

The app is meant to leave one playable file behind, so **下载后合并为 MP4** is
on by default:

- The engine muxes the selected tracks into MP4.
- If a mux is skipped or fails, the app finds this task's leftover track
  files (TS, or separate MP4/M4A tracks) and combines them with
  `ffmpeg -c copy`.
- Turning the switch off keeps the engine's raw output: separate video and
  audio tracks, or a binary-merged `.ts`. The engine still turns a normal
  single-track HLS into MP4 on its own.

## Missing segments and A/V repair

- A permanently failed segment can be skipped with **允许缺失分片继续下载**
  (`--check-segments-count false`); the detail reports how many were skipped.
- After a download, ffprobe looks for frames held far longer than the nominal
  frame duration. Those are the missing segments.
- With **自动修复缺失片段** on, the video is re-encoded to a constant frame rate
  so each gap repeats the last frame while audio continues; the file then
  resumes in sync. The repair uses `libx264 -preset ultrafast -crf 18` with a
  maxrate cap derived from the source, and replaces the original atomically.
- Turning it off keeps the engine's freeze-frame output and reports the gaps.

The settings live in `~/Library/Application Support/VidTrawl/config.json`.
Engine output is written to `~/Library/Application Support/VidTrawl/logs/`.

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
- [x] Readable download names and a merge-to-MP4 switch with a TS fallback
- [x] Task detail and engine logs
- [x] Compact window, stacked rows, progress bar and download speed
- [x] Pause / resume, cancel and retry
- [x] Settings window for merge, repair and missing-segment switches
- [x] Missing-segment and corrupt-data labels
- [x] A/V sync repair by filling video gaps with repeated frames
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
- ffmpeg and ffprobe (mux, gap detection and repair)

## Local API

Base: `http://127.0.0.1:17890`

| Method | Path | Body | Response |
|---|---|---|---|
| GET | `/health` | — | `{"ok":true,"app":"VidTrawl"}` |
| POST | `/download` | `{"url","referer","origin","ua","cookie","title"}` | `{"ok":true,"id":"..."}` or `409` if duplicate |
| GET | `/status` | — | `{"ok":true,"tasks":[...]}` |

Task objects include `progress`, `seg_done`, `seg_total`, `bytes_done`,
`bytes_total`, `speed_bps`, `eta`, `failed_segments`, `corrupt_packets`,
`gap_count`, `gap_summary` and `repaired` when known.

## Userscript

Install `userscript/vidtrawl-sender.user.js` in Tampermonkey. It only detects `.m3u8` for now.

## Deep link

`vidtrawl://open` launches the app. The userscript uses it only as a fallback when the local API is unreachable.

## License

MIT
