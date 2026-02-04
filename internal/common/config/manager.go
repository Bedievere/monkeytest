package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type ManagerConfig struct {
	Version        string
	Debug          bool
	API            APIConfig
	RabbitMQ       RabbitMQConfig
	Database       DatabaseConfig
	Redis          RedisConfig
	NodeManager    NodeManagerConfig
	Scheduler      SchedulerConfig
	Monitor        MonitorConfig
	RTMPServer     RTMPServerConfig
	HLS            HLSConfig
	Logging        LoggingConfig
	JWT            JWTConfig
}

type APIConfig struct {
	ListenAddr string
	BaseURL    string
	CORSEnabled bool
}

type RabbitMQConfig struct {
	URL                string
	NodeEventsQueue    string
	TaskEventsQueue    string
	ReconnectDelay     time.Duration
}

type DatabaseConfig struct {
	Host            string
	Port            int
	Database        string
	Username        string
	Password        string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime  time.Duration
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
	PoolSize int
}

type NodeManagerConfig struct {
	OfflineThreshold  int
	CPUThreshold     float64
	MemoryThreshold  float64
}

type SchedulerConfig struct {
	Workers         int
	TaskQueueSize   int
	TaskTimeout     time.Duration
}

type MonitorConfig struct {
	CPUThreshold    float64
	LatencyThreshold float64
	StatsInterval   time.Duration
	HistorySize    int
}

type RTMPServerConfig struct {
	Addr string
	App  string
}

type HLSConfig struct {
	SegmentDuration int
	PlaylistSize    int
	RetentionHours  int
	OutputDir       string
}

type LoggingConfig struct {
	Level  string
	Format string
	Output string
}

type JWTConfig struct {
	Secret string
	Expiry time.Duration
}

func LoadManagerConfig() (*ManagerConfig, error) {
	v := viper.New()
	v.SetConfigName("manager")
	v.SetConfigType("yaml")
	v.AddConfigPath("./configs")
	v.AddConfigPath("/etc/video-transcoding")
	v.AddConfigPath(".")

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg ManagerConfig
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}
