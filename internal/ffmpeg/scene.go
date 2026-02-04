package ffmpeg

import (
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

var sceneTimeRe = regexp.MustCompile(`pts_time:([0-9.]+)`) // from showinfo

func DetectSceneChanges(input string, threshold float64) ([]float64, error) {
	args := []string{
		"-hide_banner",
		"-i", input,
		"-vf", fmt.Sprintf("select='gt(scene,%g)',showinfo", threshold),
		"-an",
		"-f", "null",
		"-",
	}
	cmd := exec.Command("ffmpeg", args...)
	var stderr bytes.Buffer
	cmd.Stdout = &bytes.Buffer{}
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if stderr.Len() == 0 {
			return nil, fmt.Errorf("ffmpeg scene detect failed: %w", err)
		}
	}
	return parseSceneTimes(stderr.String()), nil
}

func parseSceneTimes(log string) []float64 {
	var out []float64
	lines := strings.Split(log, "\n")
	for _, line := range lines {
		m := sceneTimeRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		v, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			continue
		}
		out = append(out, v)
	}
	return out
}
