package handler

import (
	"ai-tutor-backend/internal/apperr"
	"ai-tutor-backend/internal/dto"
	"ai-tutor-backend/internal/log"
	"ai-tutor-backend/internal/usecase"
	"errors"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type MessageHandler struct {
	usecase *usecase.AiChatUseCase
	log log.Logger
}

func NewMessageHandler(usecase *usecase.AiChatUseCase, log log.Logger) *MessageHandler {
	return &MessageHandler{
		usecase: usecase,
		log: log,
	}
}

func (h *MessageHandler) GenerateInitialQuestion(c *gin.Context){
	sessionId := c.Query("sessionId")
	if sessionId == "" {
		h.log.Error("message handler generate initial question error", zap.Error(errors.New("session id query is empty")))
		writeError(c, apperr.BadRequest("400", "session id query is empty", errors.New("session id query is empty")))

		return
	}


	question, err := h.usecase.AddInitialQuestion(c.Request.Context(), sessionId)


	if err != nil {
		h.log.Error("message handler generate initial question error", zap.Error(err))
		writeError(c, err)

		return
	}

	c.JSON(200, gin.H{
		"question": question,
	})


}

func (h *MessageHandler) SendToAi(c *gin.Context){
	sessionId := c.Query("sessionId")

	if sessionId == "" {
		h.log.Error("message handler generate initial question error", zap.Error(errors.New("session id query is empty")))

		writeError(c, apperr.BadRequest("400", "session id is not provided", errors.New("session id is not provided")))

		return
	}

	var body dto.AiConfigDto

	if err := c.BindJSON(&body); err != nil {
		h.log.Error("message handle send to ai error", zap.Error(err))
		writeError(c, apperr.BadRequest("400", "request body is invalid", errors.New("request body is invalid")))
		return
	}

	response, err := h.usecase.SendToAi(c.Request.Context(), body.Message, sessionId, &body)

	if err != nil {
		h.log.Error("message handle send to ai error", zap.Error(err))
		writeError(c, apperr.Internal(err))
		return
	}

	c.JSON(200, response)



}

