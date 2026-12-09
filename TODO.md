# TODO

Full Jira-style backlog: `~/Documents/Brain/plans/vidtrawl-backlog.md`.

## Open
- [ ] ffmpeg auto-download when ffmpeg is missing.
- [ ] DASH `.mpd` detection in the userscript.
- [ ] End-to-end browser test (Tampermonkey → app).
- [ ] Validate `vidtrawl://open` shows the app window.
- [ ] Clean up the legacy `m3u8-merge` LaunchAgent and old userscript.

## Done
- [x] Compact Keka-like window (400px, 64px rows, max 5 visible, empty 78).
- [x] Settings window (380x180): merge, auto repair, allow missing.
- [x] Progress bar, speed, ETA, segments, bytes and phases.
- [x] Pause/resume, cancel and retry with resumable partials.
- [x] Missing-segment and corrupt-data labels.
- [x] ffprobe gap detection and A/V repair by repeated frames.
- [x] Per-ticket verification (VT-101..142) and final DMG build.
