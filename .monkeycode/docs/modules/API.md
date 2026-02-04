# API 服务

## 概述

API 服务是管理节点的统一入口，负责处理 HTTP 请求、路由分发、认证授权和 WebSocket 连接。

## 技术栈

- **框架**: Gin v1.9.1
- **WebSocket**: gorilla/websocket v1.5.1
- **日志**: zerolog v1.31.0

## 服务结构

```go
type Server struct {
    ctx         context.Context
    engine      *gin.Engine
    server      *http.Server
    cfg         *config.ManagerConfig
    streamMgr   *streammgr.StreamManager
    monitor     *monitor.Monitor
}
```

## 路由配置

```go
func (s *Server) setupRoutes() {
    api := s.engine.Group("/api/v1")

    // 健康检查
    api.GET("/health", s.healthCheck)

    // 直播流 API
    streams := api.Group("/streams")
    streams.POST("", s.createStream)
    streams.GET("", s.listStreams)
    streams.GET("/:id", s.getStream)
    streams.DELETE("/:id", s.deleteStream)
    streams.GET("/:id/status", s.getStreamStatus)
    streams.GET("/:id/playback", s.getPlaybackUrls)

    // 配置 API
    configs := api.Group("/configs")
    configs.POST("", s.createConfig)
    configs.GET("", s.listConfigs)
    configs.PUT("/:id", s.updateConfig)
    configs.DELETE("/:id", s.deleteConfig)

    // 节点 API
    nodes := api.Group("/nodes")
    nodes.GET("", s.listNodes)
    nodes.GET("/:id", s.getNode)

    // 统计 API
    api.GET("/stats", s.getStats)

    // 审计日志 API
    api.GET("/audit-logs", s.getAuditLogs)

    // WebSocket
    s.engine.GET("/ws/streams", s.streamsWebSocket)
    s.engine.GET("/ws/monitor", s.monitorWebSocket)
}
```

## 中间件

### 日志中间件

记录每个请求的详细信息：

```go
func loggerMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        path := c.Request.URL.Path
        query := c.Request.URL.RawQuery

        c.Next()

        end := time.Now()
        latency := end.Sub(start)

        log.Info().
            Str("method", c.Request.Method).
            Str("path", path).
            Str("query", query).
            Int("status", c.Writer.Status()).
            Dur("latency", latency).
            Str("ip", c.ClientIP()).
            Msg("API request")
    }
}
```

### CORS 中间件

```go
func corsMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*")
        c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")

        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(http.StatusNoContent)
            return
        }

        c.Next()
    }
}
```

### 认证中间件（待实现）

```go
func authMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        if token == "" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
                "error": "Missing authorization token",
            })
            return
        }

        // 验证 JWT Token
        claims, err := validateJWT(token)
        if err != nil {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
                "error": "Invalid token",
            })
            return
        }

        c.Set("userID", claims.UserID)
        c.Next()
    }
}
```

## API 处理器

### 直播流处理

| 方法 | 路径 | 描述 |
|------|--------|------|
| `POST` | `/api/v1/streams` | 创建新直播流 |
| `GET` | `/api/v1/streams` | 获取流列表 |
| `GET` | `/api/v1/streams/:id` | 获取流详情 |
| `DELETE` | `/api/v1/streams/:id` | 删除流 |
| `GET` | `/api/v1/streams/:id/status` | 获取流状态 |
| `GET` | `/api/v1/streams/:id/playback` | 获取播放地址 |

### 配置处理

| 方法 | 路径 | 描述 |
|------|--------|------|
| `POST` | `/api/v1/configs` | 创建配置 |
| `GET` | `/api/v1/configs` | 获取配置列表 |
| `PUT` | `/api/v1/configs/:id` | 更新配置 |
| `DELETE` | `/api/v1/configs/:id` | 删除配置 |

### 节点处理

| 方法 | 路径 | 描述 |
|------|--------|------|
| `GET` | `/api/v1/nodes` | 获取节点列表 |
| `GET` | `/api/v1/nodes/:id` | 获取节点详情 |

### 统计和审计

| 方法 | 路径 | 描述 |
|------|--------|------|
| `GET` | `/api/v1/stats` | 获取系统统计 |
| `GET` | `/api/v1/audit-logs` | 获取审计日志 |

## WebSocket

### 流状态推送

```go
func (s *Server) streamsWebSocket(c *gin.Context) {
    conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil {
        log.Error().Err(err).Msg("Failed to upgrade WebSocket")
        return
    }
    defer conn.Close()

    ch := s.streamMgr.Subscribe()
    defer s.streamMgr.Unsubscribe(ch)

    for {
        select {
        case msg := <-ch:
            if err := conn.WriteJSON(msg); err != nil {
                log.Error().Err(err).Msg("Failed to write WebSocket message")
                return
            }
        case <-s.ctx.Done():
            return
        }
    }
}
```

### 监控数据推送

```go
func (s *Server) monitorWebSocket(c *gin.Context) {
    conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil {
        log.Error().Err(err).Msg("Failed to upgrade WebSocket")
        return
    }
    defer conn.Close()

    ch := s.monitor.Subscribe()
    defer s.monitor.Unsubscribe(ch)

    for {
        select {
        case msg := <-ch:
            if err := conn.WriteJSON(msg); err != nil {
                log.Error().Err(err).Msg("Failed to write WebSocket message")
                return
            }
        case <-s.ctx.Done():
            return
        }
    }
}
```

## 错误处理

### 错误响应格式

```json
{
  "error": {
    "code": "ERROR_CODE",
    "message": "Error description",
    "details": {}
  }
}
```

### 错误处理函数

```go
func handleError(c *gin.Context, err error) {
    if validationErr, ok := err.(ValidationError); ok {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": gin.H{
                "code": "VALIDATION_ERROR",
                "message": validationErr.Message(),
                "details": validationErr.Details(),
            },
        })
        return
    }

    // 其他错误处理
    c.JSON(http.StatusInternalServerError, gin.H{
        "error": gin.H{
            "code": "INTERNAL_ERROR",
            "message": err.Error(),
        },
    })
}
```

## 服务器配置

```go
server := &http.Server{
    Addr:         s.cfg.API.ListenAddr,
    Handler:      s.engine,
    ReadTimeout:  30 * time.Second,
    WriteTimeout: 30 * time.Second,
    IdleTimeout:  60 * time.Second,
}
```

## 优雅关闭

```go
func (s *Server) Shutdown() error {
    log.Info().Msg("Shutting down API server")
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    return s.server.Shutdown(ctx)
}
```

## 安全配置

### 生产环境建议

1. 配置允许的域名
2. 启用 HTTPS
3. 实现速率限制
4. 添加请求签名验证
5. 配置 WAF 防火墙

### 速率限制

```go
var rateLimiter = rate.NewLimiter(100, 10, 1*time.Minute)

func rateLimitMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        if !rateLimiter.Allow() {
            c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
                "error": "Rate limit exceeded",
            })
            return
        }
        c.Next()
    }
}
```
