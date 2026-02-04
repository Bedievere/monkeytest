package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type WorkerConfig struct {
	Version     string
	Debug       bool
	Node        NodeConfig
	RabbitMQ    RabbitMQConfig
	FFmpeg      FFmpegConfig
	HLS         HLSConfig
	RTMP        RTMPConfig
	Logging     LoggingConfig
}

type NodeConfig struct {
	ID                 string
	Hostname           string
	IP                 string
	CPUCores          int
	MemoryGB          int
	MaxConcurrentTasks int
}

type FFmpegConfig struct {
	Path      string
	NiceLevel int
	LogLevel  string
	LogOutput string
}

type RTMPConfig struct {
	Enabled bool
	Addr    string
	App     string
}

func LoadWorkerConfig() (*WorkerConfig, error) {
	v := viper.New()
	v.SetConfigName("worker")
	v.SetConfigType("yaml")
	v.AddConfigPath("./configs")
	v.AddConfigPath("/etc/video-transcoding")
	v.AddConfigPath(".")

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg WorkerConfig
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}
