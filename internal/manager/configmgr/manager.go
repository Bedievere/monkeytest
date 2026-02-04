package configmgr

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/monkeycode-ai/video-transcoding-system/internal/common/config"
	"github.com/monkeycode-ai/video-transcoding-system/internal/common/models"
	"github.com/rs/zerolog/log"
)

type ConfigManager struct {
	ctx        context.Context
	cfg        *config.ManagerConfig
	configs    map[string]*OutputConfig
	configsMut sync.RWMutex
}

type OutputConfig struct {
	*models.OutputConfig
}

func NewConfigManager(ctx context.Context, cfg *config.ManagerConfig) *ConfigManager {
	return &ConfigManager{
		ctx:     ctx,
		cfg:     cfg,
		configs: make(map[string]*OutputConfig),
	}
}

func (cm *ConfigManager) CreateConfig(ctx context.Context, config *models.OutputConfig, userID string) (*models.OutputConfig, error) {
	if err := cm.validateConfig(config); err != nil {
		return nil, err
	}

	configID := uuid.New().String()
	config.ID = configID
	config.CreatedBy = userID
	config.CreatedAt = time.Now()
	config.UpdatedAt = time.Now()

	cm.configsMut.Lock()
	defer cm.configsMut.Unlock()

	cm.configs[configID] = &OutputConfig{OutputConfig: config}

	log.Info().
		Str("configId", configID).
		Str("name", config.Name).
		Msg("Output config created")

	return config, nil
}

func (cm *ConfigManager) ListConfigs(ctx context.Context) ([]*models.OutputConfig, error) {
	cm.configsMut.RLock()
	defer cm.configsMut.RUnlock()

	var result []*models.OutputConfig
	for _, cfg := range cm.configs {
		result = append(result, cfg.OutputConfig)
	}

	return result, nil
}

func (cm *ConfigManager) GetConfig(ctx context.Context, id string) (*models.OutputConfig, error) {
	cm.configsMut.RLock()
	defer cm.configsMut.RUnlock()

	cfg, exists := cm.configs[id]
	if !exists {
		return nil, ErrConfigNotFound
	}

	return cfg.OutputConfig, nil
}

func (cm *ConfigManager) UpdateConfig(ctx context.Context, id string, updates *models.OutputConfig) (*models.OutputConfig, error) {
	cm.configsMut.Lock()
	defer cm.configsMut.Unlock()

	cfg, exists := cm.configs[id]
	if !exists {
		return nil, ErrConfigNotFound
	}

	cfg.Name = updates.Name
	cfg.Params = updates.Params
	cfg.UpdatedAt = time.Now()

	log.Info().
		Str("configId", id).
		Msg("Output config updated")

	return cfg.OutputConfig, nil
}

func (cm *ConfigManager) DeleteConfig(ctx context.Context, id string) error {
	cm.configsMut.Lock()
	defer cm.configsMut.Unlock()

	cfg, exists := cm.configs[id]
	if !exists {
		return ErrConfigNotFound
	}

	if cm.isConfigInUse(id) {
		return ErrConfigInUse
	}

	delete(cm.configs, id)

	log.Info().
		Str("configId", id).
		Msg("Output config deleted")

	return nil
}

func (cm *ConfigManager) validateConfig(config *models.OutputConfig) error {
	return cm.schemaValidator.Validate(config)
}

func (cm *ConfigManager) isConfigInUse(id string) bool {
	return false
}

var ErrConfigNotFound = errors.New("config not found")
var ErrConfigInUse = errors.New("config is in use and cannot be deleted")
