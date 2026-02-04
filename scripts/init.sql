-- Video Transcoding System Database Schema
-- PostgreSQL

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Users table
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    api_key VARCHAR(64) UNIQUE,
    max_concurrent_streams INTEGER DEFAULT 5,
    is_admin BOOLEAN DEFAULT FALSE,
    is_enabled BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Nodes table
CREATE TABLE IF NOT EXISTS nodes (
    id VARCHAR(64) PRIMARY KEY,
    hostname VARCHAR(100) NOT NULL,
    ip VARCHAR(50) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'offline',
    cpu_cores INTEGER NOT NULL,
    memory_gb INTEGER NOT NULL,
    max_concurrent_tasks INTEGER NOT NULL,
    cpu_usage DECIMAL(5,2) DEFAULT 0,
    memory_usage DECIMAL(5,2) DEFAULT 0,
    current_tasks INTEGER DEFAULT 0,
    last_heartbeat TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create index on nodes.status
CREATE INDEX IF NOT EXISTS idx_nodes_status ON nodes(status);

-- Output configs table
CREATE TABLE IF NOT EXISTS output_configs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    video_encoder VARCHAR(20) NOT NULL,
    video_width INTEGER NOT NULL,
    video_height INTEGER NOT NULL,
    video_bitrate VARCHAR(20) NOT NULL,
    video_fps INTEGER NOT NULL,
    video_preset VARCHAR(20) NOT NULL,
    audio_encoder VARCHAR(20) NOT NULL,
    audio_bitrate VARCHAR(20) NOT NULL,
    audio_sample_rate INTEGER NOT NULL,
    audio_channels INTEGER NOT NULL,
    output_formats VARCHAR(50)[] NOT NULL,
    hls_segment_duration INTEGER,
    hls_playlist_size INTEGER,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(name, created_by)
);

-- Create index on output_configs.created_by
CREATE INDEX IF NOT EXISTS idx_output_configs_created_by ON output_configs(created_by);

-- Streams table
CREATE TABLE IF NOT EXISTS streams (
    id VARCHAR(64) PRIMARY KEY,
    user_id UUID REFERENCES users(id),
    input_url VARCHAR(500) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    assigned_node_id VARCHAR(64) REFERENCES nodes(id),
    input_video_width INTEGER,
    input_video_height INTEGER,
    input_video_fps INTEGER,
    input_video_codec VARCHAR(20),
    input_audio_codec VARCHAR(20),
    start_time TIMESTAMP WITH TIME ZONE,
    end_time TIMESTAMP WITH TIME ZONE,
    transcoding_duration INTEGER DEFAULT 0,
    total_bytes_processed BIGINT DEFAULT 0,
    disconnection_count INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create index on streams.user_id
CREATE INDEX IF NOT EXISTS idx_streams_user_id ON streams(user_id);

-- Create index on streams.status
CREATE INDEX IF NOT EXISTS idx_streams_status ON streams(status);

-- Create index on streams.assigned_node_id
CREATE INDEX IF NOT EXISTS idx_streams_assigned_node_id ON streams(assigned_node_id);

-- Stream output profiles table
CREATE TABLE IF NOT EXISTS stream_output_profiles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    stream_id VARCHAR(64) REFERENCES streams(id) ON DELETE CASCADE,
    profile_name VARCHAR(50) NOT NULL,
    video_encoder VARCHAR(20) NOT NULL,
    video_width INTEGER NOT NULL,
    video_height INTEGER NOT NULL,
    video_bitrate VARCHAR(20) NOT NULL,
    video_fps INTEGER NOT NULL,
    video_preset VARCHAR(20) NOT NULL,
    audio_encoder VARCHAR(20) NOT NULL,
    audio_bitrate VARCHAR(20) NOT NULL,
    audio_sample_rate INTEGER NOT NULL,
    audio_channels INTEGER NOT NULL,
    output_formats VARCHAR(50)[] NOT NULL,
    hls_path VARCHAR(500),
    rtmp_url VARCHAR(500),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create index on stream_output_profiles.stream_id
CREATE INDEX IF NOT EXISTS idx_stream_output_profiles_stream_id ON stream_output_profiles(stream_id);

-- Tasks table
CREATE TABLE IF NOT EXISTS tasks (
    id VARCHAR(64) PRIMARY KEY,
    stream_id VARCHAR(64) REFERENCES streams(id) ON DELETE CASCADE,
    node_id VARCHAR(64) REFERENCES nodes(id),
    profile_id UUID REFERENCES stream_output_profiles(id),
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    ffmpeg_pid INTEGER,
    fps DECIMAL(10,2) DEFAULT 0,
    bitrate VARCHAR(20),
    dropped_frames INTEGER DEFAULT 0,
    encoded_frames INTEGER DEFAULT 0,
    latency DECIMAL(10,3) DEFAULT 0,
    error_message TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create index on tasks.stream_id
CREATE INDEX IF NOT EXISTS idx_tasks_stream_id ON tasks(stream_id);

-- Create index on tasks.node_id
CREATE INDEX IF NOT EXISTS idx_tasks_node_id ON tasks(node_id);

-- Create index on tasks.status
CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);

-- Alerts table
CREATE TABLE IF NOT EXISTS alerts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    type VARCHAR(50) NOT NULL,
    severity VARCHAR(20) NOT NULL,
    stream_id VARCHAR(64) REFERENCES streams(id),
    node_id VARCHAR(64) REFERENCES nodes(id),
    message TEXT NOT NULL,
    context JSONB,
    acknowledged BOOLEAN DEFAULT FALSE,
    acknowledged_at TIMESTAMP WITH TIME ZONE,
    acknowledged_by UUID REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create index on alerts.type
CREATE INDEX IF NOT EXISTS idx_alerts_type ON alerts(type);

-- Create index on alerts.severity
CREATE INDEX IF NOT EXISTS idx_alerts_severity ON alerts(severity);

-- Create index on alerts.acknowledged
CREATE INDEX IF NOT EXISTS idx_alerts_acknowledged ON alerts(acknowledged);

-- Audit logs table
CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id),
    action VARCHAR(50) NOT NULL,
    resource_type VARCHAR(50) NOT NULL,
    resource_id VARCHAR(64),
    details JSONB,
    ip_address VARCHAR(50),
    user_agent VARCHAR(500),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create index on audit_logs.user_id
CREATE INDEX IF NOT EXISTS idx_audit_logs_user_id ON audit_logs(user_id);

-- Create index on audit_logs.action
CREATE INDEX IF NOT EXISTS idx_audit_logs_action ON audit_logs(action);

-- Create index on audit_logs.resource_type
CREATE INDEX IF NOT EXISTS idx_audit_logs_resource_type ON audit_logs(resource_type);

-- Create index on audit_logs.created_at
CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs(created_at);

-- Stream statistics table (for historical data)
CREATE TABLE IF NOT EXISTS stream_stats (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    stream_id VARCHAR(64) REFERENCES streams(id) ON DELETE CASCADE,
    node_id VARCHAR(64) REFERENCES nodes(id),
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    fps DECIMAL(10,2),
    bitrate VARCHAR(20),
    dropped_frames INTEGER,
    encoded_frames INTEGER,
    latency DECIMAL(10,3)
);

-- Create index on stream_stats.stream_id and timestamp
CREATE INDEX IF NOT EXISTS idx_stream_stats_stream_id_timestamp ON stream_stats(stream_id, timestamp DESC);

-- Node statistics table (for historical data)
CREATE TABLE IF NOT EXISTS node_stats (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    node_id VARCHAR(64) REFERENCES nodes(id) ON DELETE CASCADE,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    cpu_usage DECIMAL(5,2),
    memory_usage DECIMAL(5,2),
    current_tasks INTEGER
);

-- Create index on node_stats.node_id and timestamp
CREATE INDEX IF NOT EXISTS idx_node_stats_node_id_timestamp ON node_stats(node_id, timestamp DESC);

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create triggers for updated_at
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_nodes_updated_at BEFORE UPDATE ON nodes
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_output_configs_updated_at BEFORE UPDATE ON output_configs
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_streams_updated_at BEFORE UPDATE ON streams
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_tasks_updated_at BEFORE UPDATE ON tasks
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Insert default admin user (password: admin123, change in production)
INSERT INTO users (username, email, password_hash, is_admin)
VALUES ('admin', 'admin@example.com', '$2a$10$YourHashedPasswordHere', TRUE)
ON CONFLICT (username) DO NOTHING;
