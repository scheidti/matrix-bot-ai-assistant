package http

import (
	"net/http"
	"time"

	ginzap "github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
)

type Server struct {
	client *mautrix.Client
	roomID id.RoomID
	logger *zap.Logger
}

type MessageRequest struct {
	Message string `json:"message" binding:"required"`
}

func NewServer(client *mautrix.Client, roomID id.RoomID, logger *zap.Logger) *Server {
	return &Server{
		client: client,
		roomID: roomID,
		logger: logger,
	}
}

func (s *Server) SetupRoutes() *gin.Engine {
	r := gin.New()
	
	r.Use(ginzap.Ginzap(s.logger, time.RFC3339, true))
	r.Use(ginzap.RecoveryWithZap(s.logger, true))

	r.POST("/message", s.sendMessage)

	return r
}

func (s *Server) sendMessage(c *gin.Context) {
	var req MessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		s.logger.Error("Failed to bind JSON request", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON or missing message field"})
		return
	}

	content := event.MessageEventContent{
		MsgType: event.MsgText,
		Body:    req.Message,
	}

	_, err := s.client.SendMessageEvent(c.Request.Context(), s.roomID, event.EventMessage, content)
	if err != nil {
		s.logger.Error("Failed to send message to Matrix room",
			zap.String("room_id", s.roomID.String()),
			zap.String("message", req.Message),
			zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send message to Matrix room"})
		return
	}

	s.logger.Info("Message sent successfully",
		zap.String("room_id", s.roomID.String()),
		zap.String("message", req.Message))

	c.JSON(http.StatusOK, gin.H{"status": "Message sent successfully"})
}