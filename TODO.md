# TODO

Full backlog: `~/Documents/Brain/plans/vidtrawl-backlog.md`.

## Open
- [ ] Download history / record view: filter, delete one, clear all. `tasks.json`
  already stores completed/canceled records and strips their request headers.
- [ ] End-to-end browser test (Tampermonkey → app).
- [ ] Clean up the legacy `m3u8-merge` LaunchAgent and old userscript.
- [ ] Install the Windows and Linux release packages on real machines and run
  one download end to end (the GitHub Action builds them).

## Done this round (removed from the active list)
App-menu settings (⌘,), hidden title bar with traffic-light safe area, download
icon, show window on Dock activation/new task, tasks.json persistence (failed
tasks keep headers, completed strip them), two auto-retries with backoff,
approximate running size, static ffmpeg download, DASH `.mpd` detection, and
`vidtrawl://open` validation. Task rows now use circular icon actions
(pause/play, copy, retry, delete); delete also removes the task's temp dir,
partial media and log. The sender userscript anchors its list to the video's
top-right. The app now builds and runs on macOS, Windows and Linux: data
folders are per platform, child processes are killed with process groups on
Unix and `taskkill /T` on Windows, the engine is fetched per target, and
ffmpeg/ffprobe can be downloaded for each static build. A GitHub release
workflow tests, builds a universal macOS DMG, a Windows x64 installer and
Linux x64/arm64 packages, and attaches them with the userscript and
SHA256SUMS. The final macOS build is installed at `/Applications/VidTrawl.app`.
