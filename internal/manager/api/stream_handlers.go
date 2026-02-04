package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/monkeycode-ai/video-transcoding-system/internal/common/models"
)

type CreateStreamRequest struct {
	InputURL string                     `json:"inputUrl" binding:"required"`
	Profiles []models.OutputProfileInfo `json:"profiles" binding:"required,min=1"`
}

type StreamResponse struct {
	*models.Stream
	PlaybackUrls []models.PlaybackUrl `json:"playbackUrls"`
}

func (s *Server) createStream(c *gin.Context) {
	var req CreateStreamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	stream, err := s.streamMgr.CreateStream(c.Request.Context(), req.InputURL, req.Profiles)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, StreamResponse{Stream: stream})
}

func (s *Server) listStreams(c *gin.Context) {
	filters := models.StreamFilters{
		Status: c.Query("status"),
		UserID: c.GetString("userId"),
	}

	streams, err := s.streamMgr.ListStreams(c.Request.Context(), filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, streams)
}

func (s *Server) getStream(c *gin.Context) {
	id := c.Param("id")
	stream, err := s.streamMgr.GetStream(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Stream not found"})
		return
	}

	c.JSON(http.StatusOK, stream)
}

func (s *Server) deleteStream(c *gin.Context) {
	id := c.Param("id")
	if err := s.streamMgr.DeleteStream(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func (s *Server) getStreamStatus(c *gin.Context) {
	id := c.Param("id")
	status, err := s.streamMgr.GetStreamStatus(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Stream not found"})
		return
	}

	c.JSON(http.StatusOK, status)
}

func (s *Server) getPlaybackUrls(c *gin.Context) {
	id := c.Param("id")
	format := c.DefaultQuery("format", "hls")

	urls, err := s.streamMgr.GetPlaybackUrls(c.Request.Context(), id, format)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Stream not found"})
		return
	}

	c.JSON(http.StatusOK, urls)
}
