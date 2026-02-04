package parser

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/monkeycode-ai/video-transcoding-system/internal/worker/task"
	"github.com/rs/zerolog/log"
)

type FFmpegParser struct {
	ffmpegPath string
}

func NewFFmpegParser() *FFmpegParser {
	path, err := exec.LookPath("ffmpeg")
	if err != nil {
		log.Warn().Msg("FFmpeg not found in PATH, using default path")
		path = "ffmpeg"
	}

	return &FFmpegParser{
		ffmpegPath: path,
	}
}

func (fp *FFmpegParser) BuildFFmpegCommand(inputURL string, profiles []task.ProfileInfo) (*exec.Cmd, error) {
	args := fp.buildArgs(inputURL, profiles)

	log.Debug().
		Str("inputUrl", inputURL).
		Str("command", fp.ffmpegPath+" "+strings.Join(args, " ")).
		Msg("Generated FFmpeg command")

	cmd := exec.Command(fp.ffmpegPath, args...)
	return cmd, nil
}

func (fp *FFmpegParser) buildArgs(inputURL string, profiles []task.ProfileInfo) []string {
	args := []string{
		"-i", inputURL,
	}

	for _, profile := range profiles {
		args = append(args, fp.buildVideoArgs(profile.Params.Video)...)
		args = append(args, fp.buildAudioArgs(profile.Params.Audio)...)
		args = append(args, fp.buildOutputArgs(profile)...)
	}

	return args
}

func (fp *FFmpegParser) buildVideoArgs(video task.VideoParams) []string {
	maxBitrate := fp.calculateMaxBitrate(video.Bitrate)
	bufSize := fp.calculateBufferSize(video.Bitrate)

	args := []string{
		"-c:v", video.Encoder,
		"-preset", video.Preset,
		"-b:v", video.Bitrate,
		"-maxrate", maxBitrate,
		"-bufsize", bufSize,
		"-r", fmt.Sprintf("%d", video.FPS),
		"-s", fmt.Sprintf("%dx%d", video.Width, video.Height),
	}

	return args
}

func (fp *FFmpegParser) buildAudioArgs(audio task.AudioParams) []string {
	args := []string{
		"-c:a", audio.Encoder,
		"-b:a", audio.Bitrate,
		"-ar", fmt.Sprintf("%d", audio.SampleRate),
		"-ac", fmt.Sprintf("%d", audio.Channels),
	}

	return args
}

func (fp *FFmpegParser) buildOutputArgs(profile task.ProfileInfo) []string {
	var args []string

	for _, format := range profile.Params.OutputFormats {
		switch format {
		case "hls":
			hlsPath := fmt.Sprintf("/output/%s/%s/", profile.StreamID, profile.Name)
			playlistPath := hlsPath + "stream.m3u8"
			segmentPattern := hlsPath + "stream_%04d.ts"

			args = append(args,
				"-f", "hls",
				"-hls_time", fmt.Sprintf("%d", profile.Params.HLSSegmentDuration),
				"-hls_list_size", fmt.Sprintf("%d", profile.Params.HLSPlaylistSize),
				"-hls_segment_filename", segmentPattern,
				playlistPath,
			)

		case "rtmp":
			rtmpURL := fmt.Sprintf("rtmp://localhost/live/%s_%s", profile.StreamID, profile.Name)
			args = append(args, "-f", "flv", rtmpURL)
		}
	}

	return args
}

func (fp *FFmpegParser) calculateMaxBitrate(bitrate string) string {
	value, unit := fp.parseBitrate(bitrate)
	maxValue := float64(value) * 1.1

	switch unit {
	case "K":
		return fmt.Sprintf("%.0fK", maxValue)
	case "M":
		return fmt.Sprintf("%.2fM", maxValue)
	case "G":
		return fmt.Sprintf("%.2fG", maxValue)
	default:
		return bitrate
	}
}

func (fp *FFmpegParser) calculateBufferSize(bitrate string) string {
	value, unit := fp.parseBitrate(bitrate)
	bufValue := float64(value) * 1.5

	switch unit {
	case "K":
		return fmt.Sprintf("%.0fK", bufValue)
	case "M":
		return fmt.Sprintf("%.2fM", bufValue)
	case "G":
		return fmt.Sprintf("%.2fG", bufValue)
	default:
		return bitrate
	}
}

func (fp *FFmpegParser) parseBitrate(bitrate string) (int, string) {
	bitrate = strings.ToUpper(bitrate)

	if strings.HasSuffix(bitrate, "K") {
		value, _ := strconv.Atoi(strings.TrimSuffix(bitrate, "K"))
		return value, "K"
	}
	if strings.HasSuffix(bitrate, "M") {
		value, _ := strconv.Atoi(strings.TrimSuffix(bitrate, "M"))
		return value * 1024, "K"
	}
	if strings.HasSuffix(bitrate, "G") {
		value, _ := strconv.Atoi(strings.TrimSuffix(bitrate, "G"))
		return value * 1024 * 1024, "K"
	}

	value, _ := strconv.Atoi(bitrate)
	return value, ""
}

func (fp *FFmpegParser) PrettyPrintCommand(inputURL string, profiles []task.ProfileInfo) string {
	args := fp.buildArgs(inputURL, profiles)
	cmd := fp.ffmpegPath + " \\\n  " + strings.Join(args, " \\\n  ")
	return cmd
}
