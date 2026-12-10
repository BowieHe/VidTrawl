# VidTrawl

Repo: `git@github.com:BowieHe/VidTrawl.git`

Local-first m3u8 downloader for macOS, Windows and Linux.

- **VidTrawl** — native desktop app (MyGo / Go) that downloads and merges streams.
- **VidTrawl Sender** — Tampermonkey userscript that detects `.m3u8` on the page and sends it to the app.

The browser only does what it is good at (finding the stream); the app does the downloading, expanding and merging.

## How it works

```
Page (userscript)
  │  detects .m3u8
  │  POST http://127.0.0.1:17890/download
  ▼
VidTrawl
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

- A compact 400px window with a hidden title bar. On macOS only the traffic
  lights remain; Windows and Linux draw their window controls over the same
  top row. Paste a link, press the blue download icon, and the download stacks
  below.
- Up to five rows are visible; more rows scroll inside the same window.
- Two downloads run at once by default; the rest wait in the list. This avoids
  CDN rate limits (429) and range errors (416).
- Each row shows a progress bar, speed, ETA, segments, size and actions:
  - 播放 / 暂停 keeps partial segments and resumes them.
  - ✕ stops the engine, removes the task, its temp files and its partial output.
  - ↻ reuses the same save name, so downloaded segments are skipped.
  - 复制 copies the source URL on failed/canceled rows.
  - Transient failures auto-retry twice (15s, then 30s).
- Failed rows show a short reason (CDN limit, 416, first-segment failure, slow
  speed, engine exit, missing video) instead of the raw engine log.
- After a merge the app checks the output with ffprobe. An audio-only MP4 is
  marked 失败（视频轨缺失）, not 完成.
- Settings open from the app menu: **VidTrawl > 设置…** on macOS (⌘,), or the
  same item in the window menu on Windows and Linux (Ctrl+,). They contain the
  switches, download directory, concurrent limit and ffmpeg status.

If the target `<title>_t<id>.mp4` already exists, the app shows its size and asks
whether to overwrite it, save under a new name, or cancel.

## Persistence

`tasks.json` (0600, atomic) keeps failed and unfinished tasks across restarts;
a task that was downloading shows `已中断` and can resume. Failed tasks keep
Referer/Origin/UA/Cookie for retry; completed/canceled records drop those
headers. The list restores only failed and unfinished tasks; completed records
remain for a future download-history view.

The data folder is `~/Library/Application Support/VidTrawl` on macOS,
`%AppData%\VidTrawl` on Windows and `$XDG_CONFIG_HOME/VidTrawl` (usually
`~/.config/VidTrawl`) on Linux.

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

The settings live in `config.json` in the data folder above (`merge_to_mp4`,
`repair_av_sync`, `allow_missing_segments`, `download_dir`, `max_concurrent`).
Engine output is written to its `logs/` folder.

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
- [x] macOS, Windows and Linux builds with per-platform process handling
- [x] Universal macOS DMG, Windows installer and Linux packages from GitHub Actions

## Development

```sh
./scripts/fetch-engine.sh          # engine for this machine into app/bin (gitignored)
cd app
go tool mygo dev                   # run with live reload
go tool mygo build                 # package for this machine
```

`fetch-engine.sh` also takes an explicit target:

```sh
./scripts/fetch-engine.sh universal      # macOS arm64 + x64, combined with lipo
./scripts/fetch-engine.sh win-x64
./scripts/fetch-engine.sh linux-x64
./scripts/fetch-engine.sh linux-arm64
```

Then build that target:

```sh
cd app
go tool mygo build -platform darwin/universal
go tool mygo build -platform windows/amd64
go tool mygo build -platform linux/amd64
```

N_m3u8DL-RE is bundled into the app from `app/bin` (`resources` in `mygo.json`).
Set `VIDTRAWL_ENGINE_MIRROR` to a GitHub mirror prefix when its release download
is slow. ffmpeg is detected from `VIDTRAWL_FFMPEG`, the old `m3u8-merge`
`ffmpeg-static` folder, Homebrew, or `PATH`; Settings can download ffmpeg and
ffprobe for supported builds.

## Releases

Publishing a GitHub release runs `.github/workflows/release.yml`. Three build
jobs fetch the matching N_m3u8DL-RE build, run the tests, and package:

- macOS: `VidTrawl-<version>-macos-universal.dmg` — one installer for Apple
  silicon and Intel
- Windows: `VidTrawl-<version>-windows-x64-setup.exe`
- Linux: `VidTrawl-<version>-linux-x64.tar.gz`, `.deb` and `.rpm`; the same
  three for `linux-arm64`
- `vidtrawl-sender.user.js` and `SHA256SUMS.txt`

The workflow can also be started manually (Actions > Release > Run workflow);
manual runs keep everything as one `vidtrawl-release` workflow artifact instead
of attaching it to a release.

### Installing

- **macOS**: open the DMG and drag VidTrawl to Applications. The build is
  ad-hoc signed, not notarized, so on first launch right-click the app and
  choose Open — or `xattr -dr com.apple.quarantine /Applications/VidTrawl.app`.
- **Windows**: run the setup exe. SmartScreen may ask for **More info > Run
  anyway** because the installer is not code-signed.
- **Linux**: use the `.deb` (`sudo apt install ./VidTrawl-*.deb`), the `.rpm`
  (`sudo dnf install ./VidTrawl-*.rpm`), or unpack the tarball and run its
  `install.sh`, which installs into `~/.local`.

The Windows and Linux packages are not code-signed. The app still needs
`ffmpeg` and `ffprobe`; Settings downloads them when the platform has a static
build, otherwise install them with the system package manager.

## Requirements

- macOS 13+ (Apple silicon or Intel), Windows 10/11 x64, or Linux x64
- Go 1.27.3+ (MyGo), for building
- [N_m3u8DL-RE](https://github.com/nilaoda/N_m3u8DL-RE) (bundled in releases)
- ffmpeg and ffprobe (mux, gap detection and repair); Settings can download
  both, or install them with Homebrew/apt/dnf/winget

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
