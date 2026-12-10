# TODO

Full backlog: `~/Documents/Brain/plans/vidtrawl-backlog.md`.

## Open
- [ ] Download history / record view: filter, delete one, clear all. `tasks.json`
  already stores completed/canceled records and strips their request headers.
- [ ] End-to-end browser test (Tampermonkey → app).
- [ ] Clean up the legacy `m3u8-merge` LaunchAgent and old userscript.

## Done this round (removed from the active list)
App-menu settings (⌘,), hidden title bar with traffic-light safe area, download
icon, show window on Dock activation/new task, tasks.json persistence (failed
tasks keep headers, completed strip them), two auto-retries with backoff,
approximate running size, static ffmpeg download, DASH `.mpd` detection, and
`vidtrawl://open` validation. Task rows now use circular icon actions
(pause/play, copy, retry, delete); delete also removes the task's temp dir,
partial media and log. The sender userscript anchors its list to the video's
top-right. A GitHub release workflow tests, builds one universal DMG (Apple
silicon + Intel), and attaches the DMG, userscript and SHA256SUMS. The final
build is installed at `/Applications/VidTrawl.app`; the old installed app was
replaced.
