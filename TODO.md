# TODO

Full backlog: `~/Documents/Brain/plans/vidtrawl-backlog.md`.

## P0 — batch download feedback
- [ ] Failed-row actions stay visible; detail is one line, truncated, no overflow.
- [ ] Classify failure reasons (429 / 416 / first segment / slow / exit / missing video).
- [ ] Validate the final MP4 has a video stream; audio-only must be 失败, not 完成.
- [ ] Success marks the progress bar full even when segments were skipped.
- [ ] Copy-link action on failed/canceled rows.
- [ ] Queue: at most 2 concurrent downloads, the rest wait (root cause of 429/416).
- [ ] Settings: download directory, default `~/Downloads`.
- [ ] Existing target file: show its size and ask 覆盖 / 改名 / 取消 before download.

## P1
- [ ] Auto-retry 429/416/first-segment failures with backoff.
- [ ] Total size display: use downloaded + segments, or prefix `≈`.

## Remaining
- [ ] ffmpeg auto-download when missing.
- [ ] DASH `.mpd` detection in the userscript.
- [ ] End-to-end browser test (Tampermonkey → app).
- [ ] Validate `vidtrawl://open` shows the app window.
- [ ] Clean up the legacy `m3u8-merge` LaunchAgent and old userscript.

## Done before (archived)
Compact 400px UI, settings window, progress/speed, pause/cancel/retry, failure counts,
ffprobe gap detection and repeated-frame A/V repair are implemented and verified.
