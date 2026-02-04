package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/agatan/deadframe/internal/ffmpeg"
	"github.com/agatan/deadframe/internal/segment"
)

const (
	defaultFreezeThreshold = 0.003
	defaultSilenceDB       = -50.0
	defaultThreshold       = 1.0
	defaultKeep            = 1.0
	defaultSceneThreshold  = 0.01
	defaultScenePad        = 0.2
)

func main() {
	fs := flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	var (
		threshold    = fs.Float64("threshold", defaultThreshold, "min duration (seconds) to treat as dead")
		keep         = fs.Float64("keep", defaultKeep, "seconds to keep when dead segment is trimmed (split across head/tail)")
		freezeThresh = fs.Float64("freeze-threshold", defaultFreezeThreshold, "freezedetect diff threshold (lower = more sensitive)")
		silence      = fs.Bool("silence", true, "also trim silence if audio is present")
		silenceDB    = fs.Float64("silence-db", defaultSilenceDB, "silencedetect threshold in dB (e.g. -50)")
		silenceDur   = fs.Float64("silence-duration", -1, "min silence duration (seconds); default = threshold")
		scene        = fs.Bool("scene", true, "split dead segments using scene change detection")
		sceneThresh  = fs.Float64("scene-threshold", defaultSceneThreshold, "scene change threshold (lower = more sensitive)")
		scenePad     = fs.Float64("scene-pad", defaultScenePad, "seconds to protect around scene changes")
		output       = fs.String("o", "", "output file path (default: <input>.deadframe<ext>)")
		printOnly    = fs.Bool("print", false, "print detected segments and exit")
		videoCodec   = fs.String("c:v", "", "video codec (default inferred by output extension)")
		audioCodec   = fs.String("c:a", "", "audio codec (default inferred by output extension)")
		overwrite    = fs.Bool("y", false, "overwrite output if exists")
		version      = fs.Bool("version", false, "print version")
	)
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "deadframe - trim freeze/silence segments by squeezing them down")
		fmt.Fprintln(fs.Output(), "\nUsage:")
		fmt.Fprintln(fs.Output(), "  deadframe <input> [flags]")
		fmt.Fprintln(fs.Output(), "\nExamples:")
		fmt.Fprintln(fs.Output(), "  deadframe sample.webm -threshold 1")
		fmt.Fprintln(fs.Output(), "  deadframe input.mp4 -threshold 2 -keep 0.5 -o out.mp4")
		fmt.Fprintln(fs.Output(), "  deadframe audio.wav -threshold 1.5 -silence-db -45")
		fmt.Fprintln(fs.Output(), "\nFlags:")
		fs.PrintDefaults()
	}

	args := normalizeArgs(os.Args[1:])
	_ = fs.Parse(args)
	if *version {
		fmt.Println("deadframe v0.1.0")
		return
	}
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}
	input := fs.Arg(0)
	if *silenceDur < 0 {
		*silenceDur = *threshold
	}
	if *threshold < 0 || *keep < 0 {
		exitErr(errors.New("threshold/keep must be non-negative"))
	}
	if *scenePad < 0 {
		exitErr(errors.New("scene-pad must be non-negative"))
	}
	meta, err := ffmpeg.Probe(input)
	if err != nil {
		exitErr(err)
	}
	if meta.Duration <= 0 {
		exitErr(fmt.Errorf("invalid duration from ffprobe"))
	}

	var dead []segment.Segment
	if meta.HasVideo {
		freezeSegs, err := ffmpeg.DetectFreeze(input, *freezeThresh, *threshold, meta.Duration)
		if err != nil {
			exitErr(err)
		}
		dead = append(dead, freezeSegs...)
	}
	if meta.HasAudio && *silence {
		silenceSegs, err := ffmpeg.DetectSilence(input, *silenceDB, *silenceDur, meta.Duration)
		if err != nil {
			exitErr(err)
		}
		dead = append(dead, silenceSegs...)
	}
	dead = segment.Normalize(dead)

	if meta.HasVideo && *scene {
		changes, err := ffmpeg.DetectSceneChanges(input, *sceneThresh)
		if err == nil && len(changes) > 0 {
			holes := make([]segment.Segment, 0, len(changes))
			for _, t := range changes {
				holes = append(holes, segment.Segment{Start: t - *scenePad, End: t + *scenePad})
			}
			dead = segment.Subtract(dead, holes)
			dead = segment.Clamp(dead, meta.Duration)
			dead = segment.Normalize(dead)
		}
	}

	keepHead, keepTail := splitKeep(*keep)
	kept := segment.BuildKeepSegments(meta.Duration, dead, *threshold, keepHead, keepTail)

	if *printOnly {
		fmt.Printf("duration: %.3fs\n", meta.Duration)
		fmt.Printf("dead segments: %d\n", len(dead))
		for i, s := range dead {
			fmt.Printf("dead[%d]: %.3f -> %.3f (%.3fs)\n", i, s.Start, s.End, s.Duration())
		}
		fmt.Printf("kept segments: %d\n", len(kept))
		for i, s := range kept {
			fmt.Printf("keep[%d]: %.3f -> %.3f (%.3fs)\n", i, s.Start, s.End, s.Duration())
		}
		return
	}

	out := *output
	if out == "" {
		ext := filepath.Ext(input)
		base := strings.TrimSuffix(input, ext)
		out = base + ".deadframe" + ext
	}
	if !*overwrite {
		if _, err := os.Stat(out); err == nil {
			exitErr(fmt.Errorf("output exists: %s (use -y to overwrite)", out))
		}
	}

	filter, err := ffmpeg.BuildConcatFilter(kept, meta.HasVideo, meta.HasAudio)
	if err != nil {
		exitErr(err)
	}

	vCodec := *videoCodec
	aCodec := *audioCodec
	if vCodec == "" && meta.HasVideo {
		vCodec = defaultVideoCodec(out)
	}
	if aCodec == "" && meta.HasAudio {
		aCodec = defaultAudioCodec(out)
	}

	args = []string{"-hide_banner"}
	if *overwrite {
		args = append(args, "-y")
	} else {
		args = append(args, "-n")
	}
	args = append(args, "-i", input, "-filter_complex", filter.Filter)
	for _, m := range filter.Map {
		args = append(args, "-map", m)
	}
	if meta.HasVideo {
		args = append(args, "-c:v", vCodec)
	}
	if meta.HasAudio {
		args = append(args, "-c:a", aCodec)
	}
	args = append(args, out)

	cmd := exec.Command("ffmpeg", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		exitErr(fmt.Errorf("ffmpeg render failed: %w", err))
	}
}

func splitKeep(keep float64) (float64, float64) {
	if keep <= 0 {
		return 0, 0
	}
	head := keep / 2
	tail := keep - head
	return head, tail
}

func normalizeArgs(args []string) []string {
	valueFlags := map[string]bool{
		"-threshold":        true,
		"-keep":             true,
		"-freeze-threshold": true,
		"-silence-db":       true,
		"-silence-duration": true,
		"-scene-threshold":  true,
		"-scene-pad":        true,
		"-o":                true,
		"-c:v":              true,
		"-c:a":              true,
	}
	flags := make([]string, 0, len(args))
	pos := make([]string, 0, 1)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "-") {
			flags = append(flags, arg)
			if strings.Contains(arg, "=") {
				continue
			}
			if valueFlags[arg] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		pos = append(pos, arg)
	}
	return append(flags, pos...)
}

func defaultVideoCodec(out string) string {
	switch strings.ToLower(filepath.Ext(out)) {
	case ".webm":
		return "libvpx-vp9"
	case ".mp4", ".m4v", ".mov":
		return "libx264"
	default:
		return "libx264"
	}
}

func defaultAudioCodec(out string) string {
	switch strings.ToLower(filepath.Ext(out)) {
	case ".webm":
		return "libopus"
	case ".wav":
		return "pcm_s16le"
	case ".mp4", ".m4v", ".mov":
		return "aac"
	default:
		return "aac"
	}
}

func exitErr(err error) {
	fmt.Fprintln(os.Stderr, "deadframe:", err)
	os.Exit(1)
}
