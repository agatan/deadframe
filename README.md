# deadframe

A CLI tool that detects "no-motion" segments and silence, then compresses them down to a fixed duration.

Example: `deadframe sample.webm -threshold 1` will shrink any freeze/silence longer than 1 second down to 1 second.

## Requirements

- `ffmpeg` / `ffprobe`

macOS (Homebrew):

```bash
brew install ffmpeg
```

## Install

```bash
go build -o deadframe ./cmd/deadframe
```

## Usage

```bash
deadframe <input> [flags]
```

Examples:

```bash
# Compress freezes/silence longer than 1s down to 1s
deadframe sample.webm -threshold 1

# Compress freezes/silence longer than 2s down to 0.5s
deadframe input.mp4 -threshold 2 -keep 0.5 -o out.mp4

# Audio-only (wav) silence compression
deadframe audio.wav -threshold 1.5 -silence-db -45

# Only print detected segments
deadframe input.mp4 -print
```

## Flags

- `-threshold`: minimum duration (seconds) to treat as dead
- `-keep`: seconds to keep from dead segments (split across head/tail)
- `-freeze-threshold`: `freezedetect` diff threshold (lower = more sensitive)
- `-silence`: enable silence detection (if audio is present)
- `-silence-db`: `silencedetect` threshold in dB
- `-silence-duration`: minimum silence duration (seconds; defaults to `-threshold`)
- `-scene`: protect around scene changes (default on)
- `-scene-threshold`: scene change sensitivity (lower = more sensitive)
- `-scene-pad`: seconds to protect before/after scene changes
- `-o`: output path (default: `<input>.deadframe<ext>`)
- `-print`: print detected segments and exit
- `-c:v` / `-c:a`: codec overrides
- `-y`: overwrite output

## Notes

- Detection uses `ffmpeg` filters: `freezedetect`, `silencedetect`, `select(scene)`.
- Output is re-encoded (filtering requires it).
- Default codecs by extension:
  - `.webm`: `libvpx-vp9` / `libopus`
  - `.mp4`: `libx264` / `aac`
  - `.wav`: `pcm_s16le`

## For AI coding agents

- Use `-print` to inspect segments, then tune parameters.
- If detection is too aggressive, adjust `-freeze-threshold` / `-silence-db`.
- If scene changes are being cut, lower `-scene-threshold`.

## License

MIT
