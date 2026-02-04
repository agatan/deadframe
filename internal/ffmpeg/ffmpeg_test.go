package ffmpeg

import (
	"testing"

	"github.com/agatan/deadframe/internal/segment"
)

func TestParseFreeze(t *testing.T) {
	log := `freezedetect: freeze_start:2.0
freezedetect: freeze_end:5.5
freezedetect: freeze_start:10.0`
	got := parseFreeze(log, 12.0)
	want := []segment.Segment{{Start: 2.0, End: 5.5}, {Start: 10.0, End: 12.0}}
	if len(got) != len(want) {
		t.Fatalf("len=%d want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("idx %d got %+v want %+v", i, got[i], want[i])
		}
	}
}

func TestParseSilence(t *testing.T) {
	log := `silence_start: 1.2
silence_end: 3.4 | silence_duration: 2.2
silence_start: 7.0`
	got := parseSilence(log, 9.0)
	want := []segment.Segment{{Start: 1.2, End: 3.4}, {Start: 7.0, End: 9.0}}
	if len(got) != len(want) {
		t.Fatalf("len=%d want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("idx %d got %+v want %+v", i, got[i], want[i])
		}
	}
}
