package parser

import (
	"regexp"
	"strconv"
	"strings"
)

type FFmpegLogParser struct {
	frameRegex    *regexp.Regexp
	bitrateRegex  *regexp.Regexp
	errorRegex    *regexp.Regexp
}

type LogStats struct {
	Frame         int
	FPS           float64
	Bitrate       string
	Time          float64
	DroppedFrames int
}

func NewFFmpegLogParser() *FFmpegLogParser {
	return &FFmpegLogParser{
		frameRegex:   regexp.MustCompile(`frame=\s*(\d+)`),
		fpsRegex:     regexp.MustCompile(`fps=\s*([\d.]+)`),
		bitrateRegex: regexp.MustCompile(`bitrate=\s*([\d.]+[KMG]bits/s)`),
		timeRegex:    regexp.MustCompile(`time=\s*([\d:]+)`),
		errorRegex:   regexp.MustCompile(`\[error\]|\[fatal\]`),
	}
}

func (p *FFmpegLogParser) Parse(line string) (*LogStats, bool) {
	if p.errorRegex.MatchString(line) {
		return nil, true
	}

	stats := &LogStats{}

	if match := p.frameRegex.FindStringSubmatch(line); match != nil {
		stats.Frame, _ = strconv.Atoi(match[1])
	}

	if match := p.fpsRegex.FindStringSubmatch(line); match != nil {
		stats.FPS, _ = strconv.ParseFloat(match[1], 64)
	}

	if match := p.bitrateRegex.FindStringSubmatch(line); match != nil {
		stats.Bitrate = match[1]
	}

	if match := p.timeRegex.FindStringSubmatch(line); match != nil {
		stats.Time = p.parseTime(match[1])
	}

	if stats.Frame > 0 || stats.FPS > 0 {
		return stats, false
	}

	return nil, false
}

func (p *FFmpegLogParser) parseTime(timeStr string) float64 {
	parts := strings.Split(timeStr, ":")
	if len(parts) != 3 {
		return 0
	}

	hours, _ := strconv.Atoi(parts[0])
	minutes, _ := strconv.Atoi(parts[1])
	seconds, _ := strconv.ParseFloat(parts[2], 64)

	return float64(hours)*3600 + float64(minutes)*60 + seconds
}

func (p *FFmpegLogParser) IsError(line string) bool {
	return p.errorRegex.MatchString(line)
}
