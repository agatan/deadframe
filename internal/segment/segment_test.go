package segment

import "testing"

func TestNormalize(t *testing.T) {
	segs := []Segment{
		{Start: 5, End: 7},
		{Start: 1, End: 3},
		{Start: 2, End: 4},
		{Start: 8, End: 8},
	}
	got := Normalize(segs)
	want := []Segment{{Start: 1, End: 4}, {Start: 5, End: 7}}
	if len(got) != len(want) {
		t.Fatalf("len=%d want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("idx %d got %+v want %+v", i, got[i], want[i])
		}
	}
}

func TestBuildKeepSegmentsHead(t *testing.T) {
	dead := []Segment{{Start: 2, End: 6}, {Start: 10, End: 12}}
	got := BuildKeepSegments(15, dead, 1.0, 1.0, 0)
	want := []Segment{
		{Start: 0, End: 3},
		{Start: 6, End: 11},
		{Start: 12, End: 15},
	}
	if len(got) != len(want) {
		t.Fatalf("len=%d want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("idx %d got %+v want %+v", i, got[i], want[i])
		}
	}
}

func TestBuildKeepSegmentsSplit(t *testing.T) {
	dead := []Segment{{Start: 2, End: 6}}
	got := BuildKeepSegments(10, dead, 1.0, 0.5, 0.5)
	want := []Segment{
		{Start: 0, End: 2.5},
		{Start: 5.5, End: 10},
	}
	if len(got) != len(want) {
		t.Fatalf("len=%d want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("idx %d got %+v want %+v", i, got[i], want[i])
		}
	}
}
