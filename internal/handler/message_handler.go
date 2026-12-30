package handler

import (
	"ai-tutor-backend/internal/apperr"
	"ai-tutor-backend/internal/dto"
	"ai-tutor-backend/internal/log"
	"ai-tutor-backend/internal/usecase"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strconv"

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

func (h *MessageHandler) initiateLogger(c context.Context) log.Logger {
	return h.log.FromContext(c)
}

func (h *MessageHandler) SendToAi(c *gin.Context){
	logger := h.initiateLogger(c.Request.Context())
	
	sessionId := c.Query("session-id")

	if sessionId == "" {
		h.log.Error("message handler send to ai error", zap.Error(errors.New("session id query is empty")))

		writeError(c, apperr.BadRequest("400", "session id is not provided", errors.New("session id is not provided")))

		return
	}

	alternateVersion := c.DefaultQuery("alternative-version", "0")
	culturalContext := c.DefaultQuery("cultural-context", "")
	paraphraseVersionStr := c.DefaultQuery("paraphrase-version", "false")
	paraphraseVersion, _ := strconv.ParseBool(paraphraseVersionStr)


	aiType := c.DefaultQuery("type", "basic")

	logger.Debug("http request inspect", zap.String("inside", fmt.Sprintf("alternate-version=%s, cultural-context=%s, paraphrase-version=%s, ai-type=%s", alternateVersion, culturalContext, paraphraseVersion, aiType)))

	if err := c.Request.ParseMultipartForm(32 << 20); err != nil {
		logger.Error("parse multipart form error", zap.Error(err))
	} else if mf := c.Request.MultipartForm; mf != nil {
		// collect keys
		keys := make([]string, 0, len(mf.Value)+len(mf.File))
		for k := range mf.Value {
			keys = append(keys, k)
		}
		for k := range mf.File {
			keys = append(keys, k)
		}

		logger.Debug("multipart keys", zap.Any("keys", keys))
		logger.Debug("multipart values", zap.Any("values", mf.Value))
		logger.Debug("multipart files", zap.Any("files", mf.File))
	} else {
		logger.Debug("no multipart form present")
	}

	// From form-data, get value from a field named "file"
	fileHeader, err := c.FormFile("file")

	if err != nil {
		logger.Error("send sse audio message handler error", zap.Error(err))
		writeError(c, err)
		return
	}

	// Opens the uploaded file and returns a multipart.File. But it might be stored into memory, but you still don't read it
	f, err := fileHeader.Open()

	if err != nil {
		logger.Error("send sse audio message handler error", zap.Error(err))
		writeError(c, err)
		return
	}

	defer f.Close()

	// Reads everything from f and stores the result in a []byte
	b, err := io.ReadAll(f)

	if err != nil {
		logger.Error("send sse audio message handler error", zap.Error(err))
		writeError(c, err)
		return
	}

	encoded := base64.StdEncoding.EncodeToString(b)
	
	response, err := h.usecase.SendToAi(c.Request.Context(), encoded, sessionId, &dto.AiConfigDto{
		NumOfAlternativeVersion: alternateVersion,
		AlternativeVersion: alternateVersion != "0",
		CulturalContext: culturalContext,
		ParaphraseVersion: paraphraseVersion,
	})

	if err != nil {
		h.log.Error("message handler send to ai method error", zap.Error(err))
		writeError(c, apperr.Internal(err))
		return
	}

	c.JSON(200, response)



}

