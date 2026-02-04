package streammgr

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/monkeycode-ai/video-transcoding-system/internal/common/config"
	"github.com/monkeycode-ai/video-transcoding-system/internal/common/models"
	"github.com/rs/zerolog/log"
)

type StreamManager struct {
	ctx        context.Context
	cfg        *config.ManagerConfig
	streams    map[string]*Stream
	streamsMut sync.RWMutex
	subs       map[chan *models.StreamEvent]struct{}
	subsMut    sync.RWMutex
	stopCh     chan struct{}
}

type Stream struct {
	*models.Stream
}

type OutputProfileInfo struct {
	Name   string                   `json:"name"`
	Params models.OutputProfileParams `json:"params"`
}

func NewStreamManager(ctx context.Context, cfg *config.ManagerConfig) *StreamManager {
	return &StreamManager{
		ctx:     ctx,
		cfg:     cfg,
		streams: make(map[string]*Stream),
		subs:    make(map[chan *models.StreamEvent]struct{}),
		stopCh:  make(chan struct{}),
	}
}

func (sm *StreamManager) Start() {
	log.Info().Msg("Stream manager started")
}

func (sm *StreamManager) Stop() {
	close(sm.stopCh)
	sm.subsMut.Lock()
	defer sm.subsMut.Unlock()

	for ch := range sm.subs {
		close(ch)
		delete(sm.subs, ch)
	}
}

func (sm *StreamManager) CreateStream(ctx context.Context, inputURL string, profiles []OutputProfileInfo) (*models.Stream, error) {
	streamID := uuid.New().String()

	stream := &Stream{
		Stream: &models.Stream{
			ID:          streamID,
			InputURL:    inputURL,
			Status:      "pending",
			OutputProfiles: sm.convertProfiles(profiles),
			CreatedAt:   time.Now(),
		},
	}

	sm.streamsMut.Lock()
	sm.streams[streamID] = stream
	sm.streamsMut.Unlock()

	sm.notifyEvent(&models.StreamEvent{
		Type:     "stream.created",
		StreamID: streamID,
	})

	return stream.Stream, nil
}

func (sm *StreamManager) ListStreams(ctx context.Context, filters models.StreamFilters) ([]*models.Stream, error) {
	sm.streamsMut.RLock()
	defer sm.streamsMut.RUnlock()

	var result []*models.Stream
	for _, stream := range sm.streams {
		if filters.Status != "" && stream.Status != filters.Status {
			continue
		}
		if filters.UserID != "" && stream.UserID != filters.UserID {
			continue
		}
		result = append(result, stream.Stream)
	}

	return result, nil
}

func (sm *StreamManager) GetStream(ctx context.Context, id string) (*models.Stream, error) {
	sm.streamsMut.RLock()
	defer sm.streamsMut.RUnlock()

	stream, exists := sm.streams[id]
	if !exists {
		return nil, ErrStreamNotFound
	}

	return stream.Stream, nil
}

func (sm *StreamManager) DeleteStream(ctx context.Context, id string) error {
	sm.streamsMut.Lock()
	defer sm.streamsMut.Unlock()

	stream, exists := sm.streams[id]
	if !exists {
		return ErrStreamNotFound
	}

	if stream.Status == "transcoding" {
		if err := sm.StopStream(id); err != nil {
			return err
		}
	}

	delete(sm.streams, id)

	sm.notifyEvent(&models.StreamEvent{
		Type:     "stream.deleted",
		StreamID: id,
	})

	return nil
}

func (sm *StreamManager) UpdateStreamStatus(id, status string) error {
	sm.streamsMut.Lock()
	defer sm.streamsMut.Unlock()

	stream, exists := sm.streams[id]
	if !exists {
		return ErrStreamNotFound
	}

	oldStatus := stream.Status
	stream.Status = status
	stream.UpdatedAt = time.Now()

	sm.notifyEvent(&models.StreamEvent{
		Type:       "stream.status_changed",
		StreamID:   id,
		OldStatus:  oldStatus,
		NewStatus:  status,
	})

	return nil
}

func (sm *StreamManager) StopStream(id string) error {
	return sm.UpdateStreamStatus(id, "stopped")
}

func (sm *StreamManager) GetStreamStatus(ctx context.Context, id string) (*models.StreamStatus, error) {
	sm.streamsMut.RLock()
	defer sm.streamsMut.RUnlock()

	stream, exists := sm.streams[id]
	if !exists {
		return nil, ErrStreamNotFound
	}

	return &models.StreamStatus{
		StreamID: id,
		Status:   stream.Status,
		Stats:    stream.Stats,
	}, nil
}

func (sm *StreamManager) GetPlaybackUrls(ctx context.Context, id, format string) ([]models.PlaybackUrl, error) {
	sm.streamsMut.RLock()
	defer sm.streamsMut.RUnlock()

	stream, exists := sm.streams[id]
	if !exists {
		return nil, ErrStreamNotFound
	}

	if stream.Status != "transcoding" {
		return nil, ErrStreamNotReady
	}

	return sm.generatePlaybackUrls(stream, format), nil
}

func (sm *StreamManager) Subscribe() chan *models.StreamEvent {
	ch := make(chan *models.StreamEvent, 100)

	sm.subsMut.Lock()
	defer sm.subsMut.Unlock()
	sm.subs[ch] = struct{}{}

	return ch
}

func (sm *StreamManager) Unsubscribe(ch chan *models.StreamEvent) {
	sm.subsMut.Lock()
	defer sm.subsMut.Unlock()

	if _, exists := sm.subs[ch]; exists {
		close(ch)
		delete(sm.subs, ch)
	}
}

func (sm *StreamManager) notifyEvent(event *models.StreamEvent) {
	sm.subsMut.RLock()
	defer sm.subsMut.RUnlock()

	for ch := range sm.subs {
		select {
		case ch <- event:
		default:
			log.Warn().Msg("Event channel full, dropping event")
		}
	}
}

func (sm *StreamManager) convertProfiles(profiles []OutputProfileInfo) []models.OutputProfile {
	result := make([]models.OutputProfile, len(profiles))
	for i, p := range profiles {
		result[i] = models.OutputProfile{
			Name:   p.Name,
			Params: p.Params,
		}
	}
	return result
}

func (sm *StreamManager) generatePlaybackUrls(stream *Stream, format string) []models.PlaybackUrl {
	baseURL := sm.cfg.API.BaseURL

	var result []models.PlaybackUrl
	for _, profile := range stream.OutputProfiles {
		if format == "hls" {
			result = append(result, models.PlaybackUrl{
				ProfileName: profile.Name,
				Format:      "hls",
				URL:         baseURL + "/hls/" + stream.ID + "/" + profile.Name + "/stream.m3u8",
				Quality: models.QualityInfo{
					Resolution:     profile.Params.Video.Width + "x" + profile.Params.Video.Height,
					Bitrate:        profile.Params.Video.Bitrate,
					VideoEncoder:   profile.Params.Video.Encoder,
				},
			})
		} else if format == "rtmp" {
			result = append(result, models.PlaybackUrl{
				ProfileName: profile.Name,
				Format:      "rtmp",
				URL:         "rtmp://" + sm.cfg.RTMPServer.Addr + "/live/" + stream.ID + "_" + profile.Name,
				Quality: models.QualityInfo{
					Resolution:     profile.Params.Video.Width + "x" + profile.Params.Video.Height,
					Bitrate:        profile.Params.Video.Bitrate,
					VideoEncoder:   profile.Params.Video.Encoder,
				},
			})
		}
	}
	return result
}

func (sm *StreamManager) UpdateTaskStatus(taskID, status, error string) {
	log.Info().
		Str("taskId", taskID).
		Str("status", status).
		Msg("Task status updated")
}

var ErrStreamNotFound = errors.New("stream not found")
var ErrStreamNotReady = errors.New("stream not ready for playback")
