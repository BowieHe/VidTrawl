# TODO

Full backlog: `~/Documents/Brain/plans/vidtrawl-backlog.md`.

## P1
- [ ] Auto-retry 429/416/first-segment failures with a 15–30s backoff; reuse partials.
- [ ] Total size display: show downloaded + segments, or prefix the estimate with `≈`.

## Research
- [ ] AVFoundation passthrough mux / VideoToolbox repair spike. It cannot remove
  ffmpeg while N_m3u8DL-RE still probes media info; see the Brain note
  `codebase/vidtrawl-media-pipeline`.

## Remaining
- [ ] ffmpeg auto-download when missing.
- [ ] DASH `.mpd` detection in the userscript.
- [ ] End-to-end browser test (Tampermonkey → app).
- [ ] Validate `vidtrawl://open` shows the app window.
- [ ] Clean up the legacy `m3u8-merge` LaunchAgent and old userscript.

## Done this round (removed from the active list)
Readable failure reasons, single-line failure rows, copy-link button, audio-only
validation, full progress on success, download-directory setting, two-download
queue, and the existing-file overwrite/rename/cancel prompt are implemented.
