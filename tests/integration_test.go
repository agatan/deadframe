package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/agatan/deadframe/internal/ffmpeg"
	"github.com/agatan/deadframe/internal/segment"
)

func TestPipelineWithSample(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not found")
	}
	if _, err := exec.LookPath("ffprobe"); err != nil {
		t.Skip("ffprobe not found")
	}
	input := filepath.Join(".", "sample.webm")
	if _, err := os.Stat(input); err != nil {
		t.Skip("sample.webm not found")
	}

	meta, err := ffmpeg.Probe(input)
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if meta.Duration <= 0 {
		t.Fatalf("invalid duration: %f", meta.Duration)
	}
	var dead []segment.Segment
	if meta.HasVideo {
		freezeSegs, err := ffmpeg.DetectFreeze(input, 0.003, 1.0, meta.Duration)
		if err != nil {
			t.Fatalf("detect freeze: %v", err)
		}
		dead = append(dead, freezeSegs...)
	}
	if meta.HasAudio {
		silenceSegs, err := ffmpeg.DetectSilence(input, -50, 1.0, meta.Duration)
		if err != nil {
			t.Fatalf("detect silence: %v", err)
		}
		dead = append(dead, silenceSegs...)
	}
	kept := segment.BuildKeepSegments(meta.Duration, dead, 1.0, 0.5, 0.5)
	if len(kept) == 0 {
		t.Fatalf("no kept segments")
	}
}
