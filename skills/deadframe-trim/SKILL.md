---
name: deadframe-trim
description: "Use when working with the deadframe CLI to detect and trim freeze/silence segments in video/audio (webm/mp4/wav), including parameter tuning (-threshold, -keep, -freeze-threshold, -silence-db), interpreting -print output, and producing final outputs."
---

# Deadframe Trim Skill

## Quick workflow

1. Run `deadframe <input> -print` to inspect detected dead/kept segments.
2. Adjust detection parameters as needed:
   - Increase `-threshold` to require longer freeze/silence.
   - Decrease `-freeze-threshold` to detect smaller visual changes.
   - Increase/decrease `-silence-db` based on noise floor.
3. Re-run with output flags (`-o`, `-y`) to generate the trimmed file.
4. If the output container/codec is wrong, set `-c:v` / `-c:a`.

## Diagnostics

- If no segments are detected, confirm `ffmpeg`/`ffprobe` availability.
- For audio-only files, focus on `-silence-db` and `-silence-duration`.
- For video with audio, check both freeze and silence segments in `-print` output.

## References

- Parameter tuning guide: `references/parameters.md`
