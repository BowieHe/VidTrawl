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

- A compact 400px window with a hidden title bar: only the traffic lights remain.
  Paste a link, press the blue download icon, and the download stacks below.
- Up to five rows are visible; more rows scroll inside the same window.
- Two downloads run at once by default; the rest wait in the list. This avoids
  CDN rate limits (429) and range errors (416).
- Each row shows a progress bar, speed, ETA, segments, size and actions:
  - 暂停 / 继续 keeps partial segments and resumes them.
  - 取消 stops the engine.
  - 重试 reuses the same save name, so downloaded segments are skipped.
  - 复制链接 appears on failed/canceled rows.
  - Transient failures auto-retry twice (15s, then 30s).
- Failed rows show a short reason (CDN limit, 416, first-segment failure, slow
  speed, engine exit, missing video) instead of the raw engine log.
- After a merge the app checks the output with ffprobe. An audio-only MP4 is
  marked 失败（视频轨缺失）, not 完成.
- Settings open from the macOS application menu: **VidTrawl > 设置… (⌘,)**.
  They contain the switches, download directory, concurrent limit and ffmpeg status.

If the target `<title>_t<id>.mp4` already exists, the app shows its size and asks
whether to overwrite it, save under a new name, or cancel.

## Persistence

`~/Library/Application Support/VidTrawl/tasks.json` (0600, atomic) keeps failed
and unfinished tasks across restarts; a task that was downloading shows
`已中断` and can resume. Failed tasks keep Referer/Origin/UA/Cookie for retry;
completed/canceled records drop those headers. The list restores only failed
and unfinished tasks; completed records remain for a future download-history view.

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

The settings live in `~/Library/Application Support/VidTrawl/config.json`
(`merge_to_mp4`, `repair_av_sync`, `allow_missing_segments`, `download_dir`,
`max_concurrent`). Engine output is written to
`~/Library/Application Support/VidTrawl/logs/`.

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
- [x] Readable failure reasons, copy-link and full failed-row actions
- [x] Audio-only output validation; successful tasks show 100%
- [x] Download-directory setting and two-download queue
- [x] Existing-file overwrite/rename/cancel prompt
- [x] App-menu settings, hidden title bar and download icon
- [x] Persisted failed/unfinished tasks with resumable retry
- [x] Auto-retry, approximate size, static ffmpeg download, DASH detection
- [x] Download a static ffmpeg from Settings when missing
- [x] DASH `.mpd` detection in the userscript
- [x] Universal macOS release DMG (Apple silicon + Intel) from GitHub Actions

## Development

```sh
./scripts/fetch-engine.sh          # downloads N_m3u8DL-RE into app/bin (gitignored)
cd app
go tool mygo dev                   # run with live reload
go tool mygo build                 # package VidTrawl.app and .dmg
```

For a universal build that runs on both Apple silicon and Intel:

```sh
./scripts/fetch-engine.sh universal      # combine both engine builds
cd app
go tool mygo build -platform darwin/universal
```

N_m3u8DL-RE is bundled into the app from `app/bin` (`resources` in `mygo.json`).
The default `./scripts/fetch-engine.sh` fetches the engine for this Mac;
`universal` fetches both and combines them with `lipo`.
ffmpeg is detected from `VIDTRAWL_FFMPEG`, the existing `m3u8-merge`
`ffmpeg-static`, Homebrew, or `PATH`.

## Releases

Publishing a GitHub release runs `.github/workflows/release.yml`. It fetches
both N_m3u8DL-RE builds, runs the tests, and attaches:

- `VidTrawl-<version>.dmg` — one universal installer for Apple silicon and Intel
- `vidtrawl-sender.user.js` — the matching userscript
- `SHA256SUMS.txt`

The workflow can also be started manually (Actions > Release > Run workflow);
manual runs keep the files as workflow artifacts instead of attaching them to a
release.

The DMG is ad-hoc signed, not notarized. On first launch, right-click
`VidTrawl.app` and choose Open; or clear the quarantine flag:

```sh
xattr -dr com.apple.quarantine /Applications/VidTrawl.app
```

## Requirements

- macOS
- Go 1.27.3+ (MyGo)
- [N_m3u8DL-RE](https://github.com/nilaoda/N_m3u8DL-RE) (download engine)
- ffmpeg and ffprobe (mux, gap detection and repair); the app can download ffmpeg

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

Install `userscript/vidtrawl-sender.user.js` in Tampermonkey. It detects `.m3u8` and `.mpd`.

## Deep link

`vidtrawl://open` launches the app. The userscript uses it only as a fallback when the local API is unreachable.

## License

MIT
