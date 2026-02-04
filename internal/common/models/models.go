package models

import "time"

type Node struct {
	ID        string      `json:"id"`
	Hostname  string      `json:"hostname"`
	IP        string      `json:"ip"`
	Status    string      `json:"status"`
	Capabilities *Capabilities `json:"capabilities"`
	Stats     NodeStats   `json:"stats"`
	LastHeartbeat time.Time `json:"lastHeartbeat"`
	CreatedAt time.Time   `json:"createdAt"`
}

type Capabilities struct {
	MaxConcurrentTasks int `json:"maxConcurrentTasks"`
	CPUCores          int `json:"cpuCores"`
	MemoryGB          int `json:"memoryGB"`
}

type NodeStats struct {
	CPUUsage      float64 `json:"cpuUsage"`
	MemoryUsage   float64 `json:"memoryUsage"`
	CurrentTasks  int     `json:"currentTasks"`
}

type NodeEvent struct {
	Type      string            `json:"type"`
	NodeID    string            `json:"nodeId"`
	Payload   map[string]string `json:"payload,omitempty"`
	Timestamp string            `json:"timestamp"`
}

type Stream struct {
	ID              string           `json:"id"`
	UserID          string           `json:"userId"`
	InputURL        string           `json:"inputUrl"`
	Status          string           `json:"status"`
	AssignedNodeID  string           `json:"assignedNodeId"`
	InputInfo       *InputInfo       `json:"inputInfo,omitempty"`
	OutputProfiles  []OutputProfile  `json:"outputProfiles"`
	PlaybackUrls    []PlaybackUrl    `json:"playbackUrls,omitempty"`
	Stats           StreamStats      `json:"stats"`
	CreatedAt       time.Time        `json:"createdAt"`
	UpdatedAt       time.Time        `json:"updatedAt"`
}

type InputInfo struct {
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	FPS         int    `json:"fps"`
	VideoCodec  string `json:"videoCodec"`
	AudioCodec  string `json:"audioCodec"`
}

type OutputProfile struct {
	Name   string            `json:"name"`
	Params OutputProfileParams `json:"params"`
}

type OutputProfileParams struct {
	Video           VideoParams      `json:"video"`
	Audio           AudioParams      `json:"audio"`
	OutputFormats   []string        `json:"outputFormats"`
	HLSSegmentDuration int           `json:"hlsSegmentDuration,omitempty"`
	HLSPlaylistSize   int           `json:"hlsPlaylistSize,omitempty"`
}

type VideoParams struct {
	Encoder string `json:"encoder"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	Bitrate string `json:"bitrate"`
	FPS     int    `json:"fps"`
	Preset  string `json:"preset"`
}

type AudioParams struct {
	Encoder    string `json:"encoder"`
	Bitrate    string `json:"bitrate"`
	SampleRate int    `json:"sampleRate"`
	Channels   int    `json:"channels"`
}

type PlaybackUrl struct {
	ProfileName string       `json:"profileName"`
	Format     string       `json:"format"`
	URL        string       `json:"url"`
	Quality    QualityInfo  `json:"quality"`
}

type QualityInfo struct {
	Resolution     string `json:"resolution"`
	Bitrate        string `json:"bitrate"`
	VideoEncoder   string `json:"videoEncoder"`
}

type StreamStats struct {
	StartTime          time.Time `json:"startTime,omitempty"`
	EndTime            time.Time `json:"endTime,omitempty"`
	TranscodingDuration int      `json:"transcodingDuration"`
	TotalBytesProcessed int64   `json:"totalBytesProcessed"`
	DisconnectionCount int      `json:"disconnectionCount"`
}

type StreamFilters struct {
	Status string
	UserID string
}

type StreamStatus struct {
	StreamID string       `json:"streamId"`
	Status   string       `json:"status"`
	Stats    *StreamStats `json:"stats"`
}

type StreamEvent struct {
	Type      string `json:"type"`
	StreamID  string `json:"streamId"`
	OldStatus string `json:"oldStatus,omitempty"`
	NewStatus string `json:"newStatus,omitempty"`
}

type Task struct {
	ID          string       `json:"id"`
	StreamID    string       `json:"streamId"`
	NodeID      string       `json:"nodeId"`
	Profile     OutputProfile `json:"profile"`
	Status      string       `json:"status"`
	FFmpegPid   int          `json:"ffmpegPid,omitempty"`
	Stats       TaskStats    `json:"stats"`
	Error       string       `json:"error,omitempty"`
	CreatedAt   time.Time    `json:"createdAt"`
	UpdatedAt   time.Time    `json:"updatedAt"`
}

type TaskStats struct {
	FPS           float64 `json:"fps"`
	Bitrate       string  `json:"bitrate"`
	DroppedFrames int     `json:"droppedFrames"`
	EncodedFrames int     `json:"encodedFrames"`
	Latency       float64 `json:"latency"`
}

type OutputConfig struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Params    OutputProfileParams `json:"params"`
	CreatedBy string            `json:"createdBy"`
	CreatedAt time.Time         `json:"createdAt"`
	UpdatedAt time.Time         `json:"updatedAt"`
}

type OutputProfileInfo struct {
	Name   string `json:"name"`
	Params struct {
		Video  VideoParams `json:"video"`
		Audio  AudioParams `json:"audio"`
		Format string     `json:"format"`
	} `json:"params"`
}

type Alert struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Severity  string                 `json:"severity"`
	StreamID  string                 `json:"streamId,omitempty"`
	NodeID    string                 `json:"nodeId,omitempty"`
	Message   string                 `json:"message"`
	Context   map[string]interface{} `json:"context"`
	Acknowledged bool                `json:"acknowledged"`
	CreatedAt time.Time              `json:"createdAt"`
}

type MonitorEvent struct {
	Type   string   `json:"type"`
	Stats  *SystemStats `json:"stats,omitempty"`
	Alert  *Alert  `json:"alert,omitempty"`
}

type SystemStats struct {
	ActiveStreams  int       `json:"activeStreams"`
	TotalNodes     int       `json:"totalNodes"`
	OnlineNodes    int       `json:"onlineNodes"`
	AverageLatency float64   `json:"averageLatency"`
	AverageCPU     float64   `json:"averageCpu"`
	AverageMemory  float64   `json:"averageMemory"`
	Errors         int       `json:"errors"`
	LastUpdated    time.Time `json:"lastUpdated"`
}
