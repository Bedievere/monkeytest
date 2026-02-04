package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type Server struct {
	ctx         context.Context
	engine      *gin.Engine
	server      *http.Server
	cfg         *config.ManagerConfig
	streamMgr   *streammgr.StreamManager
	monitor     *monitor.Monitor
}

func NewServer(ctx context.Context, cfg *config.ManagerConfig, streamMgr *streammgr.StreamManager, monitor *monitor.Monitor) *Server {
	if cfg.Debug {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(loggerMiddleware())
	engine.Use(corsMiddleware())

	s := &Server{
		ctx:       ctx,
		engine:    engine,
		cfg:       cfg,
		streamMgr: streamMgr,
		monitor:   monitor,
	}

	s.setupRoutes()

	return s
}

func (s *Server) setupRoutes() {
	api := s.engine.Group("/api/v1")

	api.GET("/health", s.healthCheck)

	streams := api.Group("/streams")
	{
		streams.POST("", s.createStream)
		streams.GET("", s.listStreams)
		streams.GET("/:id", s.getStream)
		streams.DELETE("/:id", s.deleteStream)
		streams.GET("/:id/status", s.getStreamStatus)
		streams.GET("/:id/playback", s.getPlaybackUrls)
	}

	configs := api.Group("/configs")
	{
		configs.POST("", s.createConfig)
		configs.GET("", s.listConfigs)
		configs.PUT("/:id", s.updateConfig)
		configs.DELETE("/:id", s.deleteConfig)
	}

	nodes := api.Group("/nodes")
	{
		nodes.GET("", s.listNodes)
		nodes.GET("/:id", s.getNode)
	}

	api.GET("/stats", s.getStats)
	api.GET("/audit-logs", s.getAuditLogs)

	s.engine.GET("/ws/streams", s.streamsWebSocket)
	s.engine.GET("/ws/monitor", s.monitorWebSocket)
}

func (s *Server) Run() error {
	s.server = &http.Server{
		Addr:         s.cfg.API.ListenAddr,
		Handler:      s.engine,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Info().Str("addr", s.cfg.API.ListenAddr).Msg("Starting API server")

	return s.server.ListenAndServe()
}

func (s *Server) Shutdown() error {
	log.Info().Msg("Shutting down API server")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return s.server.Shutdown(ctx)
}

func (s *Server) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"version": s.cfg.Version,
	})
}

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
