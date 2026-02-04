package segment

import "testing"

func TestSubtract(t *testing.T) {
	segs := []Segment{{Start: 0, End: 10}}
	holes := []Segment{{Start: 2, End: 3}, {Start: 5, End: 7}}
	got := Subtract(segs, holes)
	want := []Segment{{Start: 0, End: 2}, {Start: 3, End: 5}, {Start: 7, End: 10}}
	if len(got) != len(want) {
		t.Fatalf("len=%d want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("idx %d got %+v want %+v", i, got[i], want[i])
		}
	}
}
