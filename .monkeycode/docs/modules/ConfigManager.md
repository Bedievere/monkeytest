# 配置管理器

## 概述

配置管理器负责管理转码输出配置模板，用户可以预设常用的转码参数，并在创建流时快速选择使用。

## 组件结构

```go
type ConfigManager struct {
    ctx        context.Context
    cfg        *config.ManagerConfig
    configs    map[string]*OutputConfig
    configsMut sync.RWMutex
    validator  *gojsonschema.Schema
    db         *gorm.DB
}
```

## 输出配置模型

```go
type OutputConfig struct {
    ID        string            `json:"id"`
    Name      string            `json:"name"`
    Params    OutputProfileParams `json:"params"`
    CreatedBy string            `json:"createdBy"`
    CreatedAt time.Time         `json:"createdAt"`
    UpdatedAt time.Time         `json:"updatedAt"`
}

type OutputProfileParams struct {
    Video       VideoParams      `json:"video"`
    Audio       AudioParams      `json:"audio"`
    OutputFormats []string        `json:"outputFormats"`
    HLSSegmentDuration int           `json:"hlsSegmentDuration,omitempty"`
    HLSPlaylistSize   int           `json:"hlsPlaylistSize,omitempty"`
}
```

## 核心操作

### 创建配置

```go
func (cm *ConfigManager) CreateConfig(ctx context.Context, config *models.OutputConfig, userID string) (*models.OutputConfig, error) {
    // 1. 验证配置参数
    if err := cm.validateConfig(config); err != nil {
        return nil, err
    }

    // 2. 生成配置 ID
    configID := uuid.New().String()

    // 3. 保存到数据库
    if err := cm.db.Create(&models.OutputConfig{
        ID:        configID,
        Name:      config.Name,
        Params:    config.Params,
        CreatedBy: userID,
    }).Error; err != nil {
        return nil, err
    }

    // 4. 添加到内存
    cm.configsMut.Lock()
    defer cm.configsMut.Unlock()

    cm.configs[configID] = &OutputConfig{
        OutputConfig: config,
    }

    return cm.configs[configID].OutputConfig, nil
}
```

### 验证配置

```go
func (cm *ConfigManager) validateConfig(config *models.OutputConfig) error {
    // 使用 JSON Schema 验证
    loader := gojsonschema.NewStringLoader(cm.schemaContent)
    schema, err := gojsonschema.Compile(loader)
    if err != nil {
        return fmt.Errorf("failed to compile schema: %w", err)
    }

    result, err := schema.Validate(config.Params)
    if err != nil {
        return fmt.Errorf("validation error: %w", err)
    }

    if !result.Valid() {
        return fmt.Errorf("invalid config params: %v", result.Errors())
    }

    return nil
}
```

### 获取配置列表

```go
func (cm *ConfigManager) ListConfigs(ctx context.Context) ([]*models.OutputConfig, error) {
    var configs []*models.OutputConfig
    if err := cm.db.Order("created_at DESC").Find(&configs).Error; err != nil {
        return nil, err
    }
    return configs, nil
}
```

### 获取配置详情

```go
func (cm *ConfigManager) GetConfig(ctx context.Context, id string) (*models.OutputConfig, error) {
    cm.configsMut.RLock()
    defer cm.configsMut.RUnlock()

    config, exists := cm.configs[id]
    if !exists {
        return nil, ErrConfigNotFound
    }

    return config.OutputConfig, nil
}
```

### 更新配置

```go
func (cm *ConfigManager) UpdateConfig(ctx context.Context, id string, updates *models.OutputConfig) (*models.OutputConfig, error) {
    cm.configsMut.Lock()
    defer cm.configsMut.Unlock()

    config, exists := cm.configs[id]
    if !exists {
        return nil, ErrConfigNotFound
    }

    // 更新字段
    if updates.Name != "" {
        config.Name = updates.Name
    }
    if updates.Params != nil {
        config.Params = updates.Params
    }

    // 验证更新后的配置
    if err := cm.validateConfig(config.OutputConfig); err != nil {
        return nil, err
    }

    // 保存到数据库
    if err := cm.db.Save(config.OutputConfig).Error; err != nil {
        return nil, err
    }

    config.UpdatedAt = time.Now()

    return config.OutputConfig, nil
}
```

### 删除配置

```go
func (cm *ConfigManager) DeleteConfig(ctx context.Context, id string) error {
    // 1. 检查配置是否被使用
    if cm.isConfigInUse(id) {
        return ErrConfigInUse
    }

    // 2. 删除
    if err := cm.db.Delete(&models.OutputConfig{}, "id = ?", id).Error; err != nil {
        return err
    }

    // 3. 从内存移除
    cm.configsMut.Lock()
    defer cm.configsMut.Unlock()

    delete(cm.configs, id)

    log.Info().Str("configId", id).Msg("Config deleted")
    return nil
}
```

### 检查配置使用状态

```go
func (cm *ConfigManager) isConfigInUse(configID string) bool {
    // 查询是否有正在进行的流使用该配置
    var count int64
    cm.db.Model(&models.Stream{}).
        Where("output_configs @> ?", configID).
        Count("id")

    return count > 0
}
```

## JSON Schema 验证

### Schema 定义

```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "required": ["video", "audio"],
  "properties": {
    "video": {
      "type": "object",
      "required": ["encoder", "width", "height", "bitrate", "fps", "preset"],
      "properties": {
        "encoder": {
          "type": "string",
          "enum": ["libx264", "libx265"]
        },
        "width": {
          "type": "integer",
          "minimum": 240,
          "maximum": 4096
        },
        "height": {
          "type": "integer",
          "minimum": 240,
          "maximum": 4096
        },
        "bitrate": {
          "type": "string",
          "pattern": "^\\d+[KMG]$"
        },
        "fps": {
          "type": "integer",
          "minimum": 1,
          "maximum": 120
        },
        "preset": {
          "type": "string",
          "enum": ["ultrafast", "superfast", "veryfast", "faster", "fast", "medium", "slow", "slower", "veryslow"]
        }
      }
    },
    "audio": {
      "type": "object",
      "required": ["encoder", "bitrate", "sampleRate", "channels"],
      "properties": {
        "encoder": {
          "type": "string",
          "enum": ["aac"]
        },
        "bitrate": {
          "type": "string",
          "pattern": "^\\d+[KMG]$"
        },
        "sampleRate": {
          "type": "integer",
          "enum": [44100, 48000]
        },
        "channels": {
          "type": "integer",
          "enum": [1, 2]
        }
      }
    },
    "outputFormats": {
      "type": "array",
      "items": {
        "type": "string",
        "enum": ["hls", "rtmp"]
      }
    },
    "hlsSegmentDuration": {
      "type": "integer",
      "minimum": 1,
      "maximum": 10
    },
    "hlsPlaylistSize": {
      "type": "integer",
      "minimum": 3,
      "maximum": 10
    }
  }
}
```

## 预设配置

### H.264 预设

| 名称 | 分辨率 | 码率 | FPS | Preset |
|------|---------|------|-----|--------|
| 1080p 标准 | 1920x1080 | 5000K | 30 | veryfast |
| 1080p 高清 | 1920x1080 | 8000K | 30 | fast |
| 720p 高清 | 1280x720 | 2500K | 30 | veryfast |
| 720p 标清 | 1280x720 | 1500K | 30 | veryfast |
| 480p 标清 | 854x480 | 1000K | 30 | veryfast |
| 480p 移动 | 640x360 | 600K | 30 | veryfast |
| 360p 移动 | 640x360 | 400K | 30 | veryfast |

### H.265 预设

| 名称 | 分辨率 | 码率 | FPS | Preset |
|------|---------|------|-----|--------|
| 1080p 高效 | 1920x1080 | 3000K | 30 | veryfast |
| 720p 高清 | 1280x720 | 1500K | 30 | veryfast |
| 480p 标清 | 854x480 | 600K | 30 | veryfast |

## 配置管理 API

### 配置相关路由

```go
configs := api.Group("/configs")
configs.POST("", s.createConfig)
configs.GET("", s.listConfigs)
configs.PUT("/:id", s.updateConfig)
configs.DELETE("/:id", s.deleteConfig)
```

### 创建配置处理

```go
func (s *Server) createConfig(c *gin.Context) {
    var req CreateConfigRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": gin.H{
                "code": "VALIDATION_ERROR",
                "message": err.Error(),
            },
        })
        return
    }

    userID := c.GetString("userID")

    config, err := s.configMgr.CreateConfig(c.Request.Context(), &req.Config, userID)
    if err != nil {
        handleError(c, err)
        return
    }

    c.JSON(http.StatusCreated, config)
}
```

## 数据持久化

### 数据库表

```sql
CREATE TABLE output_configs (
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
```

## 监控指标

### 配置级指标

| 指标 | 说明 |
|------|------|
| 总配置数量 | 所有创建的配置数量 |
| 活跃配置数量 | 当前被流使用的配置数量 |
| 编码器分布 | H.264 vs H.265 使用比例 |
| 分辨率分布 | 各分辨率配置的数量 |
| 配置创建趋势 | 按时间统计的配置创建数量 |

## 错误处理

### 错误类型

| 错误 | HTTP 状态 | 描述 |
|------|-----------|------|
| `VALIDATION_ERROR` | 400 | 配置参数验证失败 |
| `CONFIG_NOT_FOUND` | 404 | 配置不存在 |
| `CONFIG_IN_USE` | 409 | 配置正在使用中 |
| `DUPLICATE_NAME` | 409 | 同名配置已存在 |

## 扩展点

### 配置共享

支持配置跨用户共享：

```go
type OutputConfig struct {
    ...
    IsPublic    bool   `json:"isPublic"`
    OwnerID     string `json:"ownerId"`
    SharedWith  []string `json:"sharedWith"`
}
```

### 配置版本

支持配置版本管理：

```go
type OutputConfigVersion struct {
    ConfigID   string `json:"configId"`
    Version    int    `json:"version"`
    Name       string `json:"name"`
    Params     ...    `json:"params"`
}
```

### 配置导入导出

支持批量导入和导出配置：

```go
func (cm *ConfigManager) ImportConfigs(configs []models.OutputConfig) error {
    // 验证并批量创建
}

func (cm *ConfigManager) ExportConfigs() ([]byte, error) {
    // 导出所有配置为 JSON
}
```
