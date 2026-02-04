package ffmpeg

import (
	"fmt"
	"strings"

	"github.com/agatan/deadframe/internal/segment"
)

type ConcatSpec struct {
	Filter string
	Map    []string
}

func BuildConcatFilter(segs []segment.Segment, hasVideo, hasAudio bool) (ConcatSpec, error) {
	if len(segs) == 0 {
		return ConcatSpec{}, fmt.Errorf("no segments to keep")
	}
	if !hasVideo && !hasAudio {
		return ConcatSpec{}, fmt.Errorf("no audio or video streams")
	}

	var b strings.Builder
	for i, s := range segs {
		if hasVideo {
			fmt.Fprintf(&b, "[0:v]trim=start=%g:end=%g,setpts=PTS-STARTPTS[v%d];", s.Start, s.End, i)
		}
		if hasAudio {
			fmt.Fprintf(&b, "[0:a]atrim=start=%g:end=%g,asetpts=PTS-STARTPTS[a%d];", s.Start, s.End, i)
		}
	}
	if hasVideo && hasAudio {
		for i := range segs {
			fmt.Fprintf(&b, "[v%d][a%d]", i, i)
		}
		fmt.Fprintf(&b, "concat=n=%d:v=1:a=1[v][a]", len(segs))
		return ConcatSpec{Filter: b.String(), Map: []string{"[v]", "[a]"}}, nil
	}
	if hasVideo {
		for i := range segs {
			fmt.Fprintf(&b, "[v%d]", i)
		}
		fmt.Fprintf(&b, "concat=n=%d:v=1:a=0[v]", len(segs))
		return ConcatSpec{Filter: b.String(), Map: []string{"[v]"}}, nil
	}
	for i := range segs {
		fmt.Fprintf(&b, "[a%d]", i)
	}
	fmt.Fprintf(&b, "concat=n=%d:v=0:a=1[a]", len(segs))
	return ConcatSpec{Filter: b.String(), Map: []string{"[a]"}}, nil
}
