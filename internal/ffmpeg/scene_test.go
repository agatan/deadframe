package ffmpeg

import "testing"

func TestParseSceneTimes(t *testing.T) {
	log := "[Parsed_showinfo_1] n: 0 pts: 2960 pts_time:2.96 duration: 40\n[Parsed_showinfo_1] n: 1 pts: 5120 pts_time:5.12"
	got := parseSceneTimes(log)
	if len(got) != 2 {
		t.Fatalf("len=%d want 2", len(got))
	}
	if got[0] != 2.96 || got[1] != 5.12 {
		t.Fatalf("unexpected times: %+v", got)
	}
}
