package segment

import (
	"fmt"
	"sort"
)

// Segment represents a half-open interval [Start, End) in seconds.
type Segment struct {
	Start float64
	End   float64
}

func (s Segment) Duration() float64 {
	if s.End <= s.Start {
		return 0
	}
	return s.End - s.Start
}

// Validate ensures Start/End are sane.
func (s Segment) Validate() error {
	if s.Start < 0 || s.End < 0 {
		return fmt.Errorf("segment must be non-negative: %+v", s)
	}
	if s.End < s.Start {
		return fmt.Errorf("segment end before start: %+v", s)
	}
	return nil
}

// Normalize merges overlaps and sorts by start.
func Normalize(segs []Segment) []Segment {
	clean := make([]Segment, 0, len(segs))
	for _, s := range segs {
		if s.End <= s.Start {
			continue
		}
		clean = append(clean, s)
	}
	if len(clean) == 0 {
		return nil
	}
	sort.Slice(clean, func(i, j int) bool {
		if clean[i].Start == clean[j].Start {
			return clean[i].End < clean[j].End
		}
		return clean[i].Start < clean[j].Start
	})

	merged := []Segment{clean[0]}
	for _, s := range clean[1:] {
		last := &merged[len(merged)-1]
		if s.Start <= last.End {
			if s.End > last.End {
				last.End = s.End
			}
			continue
		}
		merged = append(merged, s)
	}
	return merged
}

// Clamp trims segments to [0, duration].
func Clamp(segs []Segment, duration float64) []Segment {
	if duration <= 0 {
		return nil
	}
	out := make([]Segment, 0, len(segs))
	for _, s := range segs {
		if s.End <= 0 || s.Start >= duration {
			continue
		}
		start := s.Start
		if start < 0 {
			start = 0
		}
		end := s.End
		if end > duration {
			end = duration
		}
		if end > start {
			out = append(out, Segment{Start: start, End: end})
		}
	}
	return out
}

// BuildKeepSegments converts dead segments into kept segments.
// For dead segments >= minDead, keep keepHead seconds at the head and keepTail seconds at the tail.
// For shorter dead segments, keep them as live.
func BuildKeepSegments(duration float64, dead []Segment, minDead, keepHead, keepTail float64) []Segment {
	if duration <= 0 {
		return nil
	}
	dead = Normalize(Clamp(dead, duration))
	if len(dead) == 0 {
		return []Segment{{Start: 0, End: duration}}
	}
	if minDead < 0 {
		minDead = 0
	}
	if keepHead < 0 {
		keepHead = 0
	}
	if keepTail < 0 {
		keepTail = 0
	}

	kept := make([]Segment, 0, len(dead)*2+1)
	cursor := 0.0
	for _, d := range dead {
		if d.Start > cursor {
			kept = append(kept, Segment{Start: cursor, End: d.Start})
		}
		dur := d.Duration()
		if dur < minDead {
			kept = append(kept, d)
		} else {
			if keepHead+keepTail >= dur {
				kept = append(kept, d)
			} else {
				if keepHead > 0 {
					end := d.Start + keepHead
					if end > d.End {
						end = d.End
					}
					if end > d.Start {
						kept = append(kept, Segment{Start: d.Start, End: end})
					}
				}
				if keepTail > 0 {
					start := d.End - keepTail
					if start < d.Start {
						start = d.Start
					}
					if d.End > start {
						kept = append(kept, Segment{Start: start, End: d.End})
					}
				}
			}
		}
		cursor = d.End
	}
	if cursor < duration {
		kept = append(kept, Segment{Start: cursor, End: duration})
	}
	return Normalize(kept)
}
