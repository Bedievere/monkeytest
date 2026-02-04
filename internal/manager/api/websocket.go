package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func (s *Server) streamsWebSocket(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Error().Err(err).Msg("Failed to upgrade WebSocket")
		return
	}
	defer conn.Close()

	log.Info().Msg("Streams WebSocket connected")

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

func (s *Server) monitorWebSocket(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Error().Err(err).Msg("Failed to upgrade WebSocket")
		return
	}
	defer conn.Close()

	log.Info().Msg("Monitor WebSocket connected")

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
