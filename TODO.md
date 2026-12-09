# TODO

Full backlog: `~/Documents/Brain/plans/vidtrawl-backlog.md`.

## Open
- [ ] Download history / record view: filter, delete one, clear all. `tasks.json`
  already stores completed/canceled records and strips their request headers.
- [ ] End-to-end browser test (Tampermonkey → app).
- [ ] Validate `vidtrawl://open` shows the app window.
- [ ] Clean up the legacy `m3u8-merge` LaunchAgent and old userscript.

## Done this round (removed from the active list)
App-menu settings (⌘,), hidden title bar with traffic-light safe area, download
icon, show window on Dock activation/new task, tasks.json persistence (failed
tasks keep headers, completed strip them), two auto-retries with backoff,
approximate running size, static ffmpeg download, and DASH `.mpd` detection.
