# Issue 639 — quality badge jitter, evidence

## Issue recording

Downloaded from the attachment in issue #639 (`6c298403-5146-408a-b753-022a4fa40c0f`):
286×110, 30 fps, 509 frames. Measuring the gold badge border frame by frame, its x
moves between 140 and 141 video pixels at about one-second intervals while playing
(frames 84, 116, 144, 298, 418, 448) and stays put while paused; y and size do not change.
The times row's two spacers moved the badge as the clock strings changed width.

## Isolated-profile reproduction

Built from the worktree, fresh `CLOUDY_MCP_PROFILE` profiles, signed out, muted, hidden.
The app's UI font was set to Candara for both builds: it has proportional digits and no
`tnum` feature, reproducing the width changes of the reporter's Windows font fallback.
Local FLAC 44.1 kHz/16-bit ("无损"), Now Playing, `npCalm` off.

Badge middle minus progress-bar middle, in DIPs, at several player positions:

| position | before (`cloudy-before`) | after (`cloudy-after`) |
|---|---|---|
| 0:05 | −1.5 | 0.0 |
| 0:09 | −0.5 | 0.0 |
| 0:10 | −2.5 | 0.0 |
| 0:59 | −0.5 | 0.0 |
| 1:00 | −2.5 | 0.0 |
| 1:01 | −3.5 | 0.0 |

Window sizes 1180×780, 1000×760, 1400×900: after stays at 0.0 throughout; before drifts
with the changing clock text and with resize, and badge width/height stays 34.6×16.0 in
both builds, so the jitter was the badge's position, not its size.

## Files

- `comparison_context.png` — before/after at 0:00 and 0:09, red line at the progress
  centre: before moves from left to right of the line, after stays on it.
- `comparison_zoom.png` — closer crop of the badge and progress bar.
- `jitter_before_after.gif` — the two recordings side by side (left before, right after).
- `before_*` / `after_*_full.png` — the full-window frames used above.

Now Playing is `onDark` in both themes, so its appearance does not change between light
and dark; the badge is the same on either theme.
