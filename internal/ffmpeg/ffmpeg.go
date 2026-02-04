package ffmpeg

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/agatan/deadframe/internal/segment"
)

type ProbeResult struct {
	Duration float64
	HasVideo bool
	HasAudio bool
}

type probeJSON struct {
	Format struct {
		Duration string `json:"duration"`
	} `json:"format"`
	Streams []struct {
		CodecType string `json:"codec_type"`
	} `json:"streams"`
}

func Probe(input string) (ProbeResult, error) {
	cmd := exec.Command("ffprobe", "-v", "error", "-show_streams", "-show_format", "-of", "json", input)
	out, err := cmd.Output()
	if err != nil {
		return ProbeResult{}, fmt.Errorf("ffprobe failed: %w", err)
	}
	var pj probeJSON
	if err := json.Unmarshal(out, &pj); err != nil {
		return ProbeResult{}, fmt.Errorf("ffprobe parse failed: %w", err)
	}
	dur, _ := strconv.ParseFloat(pj.Format.Duration, 64)
	res := ProbeResult{Duration: dur}
	for _, s := range pj.Streams {
		switch s.CodecType {
		case "video":
			res.HasVideo = true
		case "audio":
			res.HasAudio = true
		}
	}
	return res, nil
}

var (
	freezeStartRe = regexp.MustCompile(`freeze_start:\s*([0-9.]+)`) // ffmpeg log
	freezeEndRe   = regexp.MustCompile(`freeze_end:\s*([0-9.]+)`)   // ffmpeg log
	silenceStart  = regexp.MustCompile(`silence_start:\s*([0-9.]+)`)
	silenceEnd    = regexp.MustCompile(`silence_end:\s*([0-9.]+)`)
)

func DetectFreeze(input string, diffThreshold, minDuration, mediaDuration float64) ([]segment.Segment, error) {
	args := []string{"-hide_banner", "-i", input, "-vf", fmt.Sprintf("freezedetect=n=%g:d=%g", diffThreshold, minDuration), "-an", "-f", "null", "-"}
	cmd := exec.Command("ffmpeg", args...)
	var stderr bytes.Buffer
	cmd.Stdout = &bytes.Buffer{}
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		// ffmpeg returns non-zero for some inputs; still parse output if possible
		if stderr.Len() == 0 {
			return nil, fmt.Errorf("ffmpeg freezedetect failed: %w", err)
		}
	}
	return parseFreeze(stderr.String(), mediaDuration), nil
}

func DetectSilence(input string, dbThreshold, minDuration, mediaDuration float64) ([]segment.Segment, error) {
	args := []string{"-hide_banner", "-i", input, "-af", fmt.Sprintf("silencedetect=n=%gdB:d=%g", dbThreshold, minDuration), "-vn", "-f", "null", "-"}
	cmd := exec.Command("ffmpeg", args...)
	var stderr bytes.Buffer
	cmd.Stdout = &bytes.Buffer{}
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if stderr.Len() == 0 {
			return nil, fmt.Errorf("ffmpeg silencedetect failed: %w", err)
		}
	}
	return parseSilence(stderr.String(), mediaDuration), nil
}

func parseFreeze(log string, duration float64) []segment.Segment {
	var segs []segment.Segment
	lines := strings.Split(log, "\n")
	var current *segment.Segment
	for _, line := range lines {
		if m := freezeStartRe.FindStringSubmatch(line); m != nil {
			v, _ := strconv.ParseFloat(m[1], 64)
			current = &segment.Segment{Start: v}
			continue
		}
		if m := freezeEndRe.FindStringSubmatch(line); m != nil {
			v, _ := strconv.ParseFloat(m[1], 64)
			if current != nil {
				current.End = v
				segs = append(segs, *current)
				current = nil
			}
		}
	}
	if current != nil {
		current.End = duration
		segs = append(segs, *current)
	}
	return segs
}

func parseSilence(log string, duration float64) []segment.Segment {
	var segs []segment.Segment
	lines := strings.Split(log, "\n")
	var current *segment.Segment
	for _, line := range lines {
		if m := silenceStart.FindStringSubmatch(line); m != nil {
			v, _ := strconv.ParseFloat(m[1], 64)
			current = &segment.Segment{Start: v}
			continue
		}
		if m := silenceEnd.FindStringSubmatch(line); m != nil {
			v, _ := strconv.ParseFloat(m[1], 64)
			if current != nil {
				current.End = v
				segs = append(segs, *current)
				current = nil
			}
		}
	}
	if current != nil {
		current.End = duration
		segs = append(segs, *current)
	}
	return segs
}
