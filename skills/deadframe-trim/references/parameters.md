# Parameter Tuning Guide

## Freeze detection

`-freeze-threshold` controls `ffmpeg`'s `freezedetect` sensitivity. Lower values detect smaller differences.

Typical values:
- `0.003` (default)
- `0.001` for more sensitive detection
- `0.01` for less sensitive detection

`-threshold` is the minimum duration to treat as dead.

## Silence detection

`-silence-db` is the dB threshold used by `silencedetect`.

Typical values:
- `-50` (default) for normal recordings
- `-45` for noisier audio
- `-60` for quiet sources

`-silence-duration` defaults to `-threshold` when unset.

## Debugging

- Use `deadframe <input> -print` to view raw segments.
- If segments look too fragmented, increase `-threshold` or reduce sensitivity.
