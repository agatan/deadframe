package segment

// Subtract removes holes from segments and returns remaining pieces.
func Subtract(segs []Segment, holes []Segment) []Segment {
	segs = Normalize(segs)
	holes = Normalize(holes)
	if len(segs) == 0 || len(holes) == 0 {
		return segs
	}
	out := make([]Segment, 0, len(segs))
	j := 0
	for _, s := range segs {
		curStart := s.Start
		curEnd := s.End
		for j < len(holes) && holes[j].End <= curStart {
			j++
		}
		k := j
		for k < len(holes) && holes[k].Start < curEnd {
			h := holes[k]
			if h.Start > curStart {
				out = append(out, Segment{Start: curStart, End: min(h.Start, curEnd)})
			}
			if h.End >= curEnd {
				curStart = curEnd
				break
			}
			curStart = max(h.End, curStart)
			k++
		}
		if curStart < curEnd {
			out = append(out, Segment{Start: curStart, End: curEnd})
		}
	}
	return Normalize(out)
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
