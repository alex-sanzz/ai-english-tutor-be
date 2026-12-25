package handler

import (
	"ai-tutor-backend/internal/config"
	"ai-tutor-backend/internal/dto"
	"ai-tutor-backend/internal/infrastructure/sse"
	"ai-tutor-backend/internal/log"
	"ai-tutor-backend/internal/models"
	"ai-tutor-backend/internal/usecase"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type SseMessageHandler struct {
	sseBroker          *sse.SseBroker
	aiChatUseCase      *usecase.AiSseChatUseCase
	sessionRoomUseCase *usecase.SessionRoomUseCase
	transcribeUseCase  *usecase.TranscribeUseCase
	log                log.Logger
	aiCfg              *config.AiConfig
}

func NewSseMessageHandler(sseBroker *sse.SseBroker, aiChatUseCase *usecase.AiSseChatUseCase, sessionRoomUseCase *usecase.SessionRoomUseCase, transcribeUseCase *usecase.TranscribeUseCase, logger log.Logger, aiCfg *config.AiConfig) *SseMessageHandler {
	return &SseMessageHandler{
		sseBroker:          sseBroker,
		aiChatUseCase:      aiChatUseCase,
		sessionRoomUseCase: sessionRoomUseCase,
		transcribeUseCase:  transcribeUseCase,
		log:                logger,
		aiCfg:              aiCfg,
	}
}

func (h *SseMessageHandler) initiateLogger(c context.Context) log.Logger {
	return h.log.FromContext(c)
}

func (h *SseMessageHandler) FindRecentMessages(c *gin.Context) {
	n := c.Query("n")
	sessionId := c.Param("sessionId")

	limit, err := strconv.ParseInt(n, 10, 32)

	if err != nil {
		h.log.Error("message handler find recent messages error :", zap.Error(err))
		writeError(c, err)

		return
	}

	if limit <= 0 {
		h.log.Warn("message handler find recent messages error : limit is less than zero")
		writeError(c, err)
		return
	}

	result, err := h.aiChatUseCase.FindRecentMessages(c.Request.Context(), sessionId, int32(limit))

	if err != nil {
		h.log.Error("message handler find recent messages error :", zap.Error(err))

		writeError(c, err)

		return
	}

	c.JSON(200, result)

}

func (h *SseMessageHandler) RegisterSse(c *gin.Context) {
	logger := h.initiateLogger(c.Request.Context())
	rw := c.Writer
	req := c.Request

	rw.Header().Set("Content-Type", "text/event-stream")
	rw.Header().Set("Cache-Control", "no-cache")
	rw.Header().Set("Connection", "keep-alive")
	rw.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := rw.(http.Flusher)

	if !ok {

		logger.Error("register sse handler error", zap.Error(fmt.Errorf("cannot flush http")))
		return

	}

	sessionId, exist := c.GetQuery("sessionId")

	if !exist {
		h.sendSseEvent(rw, flusher, "error", dto.SseEvent{
			MessageId: time.Now().String(),
			Message:   "failed to initiate session",
			Role:      "",
		})
		return
	}

	messageChan := make(chan dto.SseChatMessageRequest)

	// sessionId, err := h.sessionRoomUseCase.CreateSessionRoom(c.Request.Context(), userId.(string), roomType)

	// if err != nil {
	// 	h.log.Error("create session room sse handler error", zap.Error(err))
	// 	h.sendSseEvent(rw, flusher, "error", dto.SseEvent{
	// 		MessageId: time.Now().String(),
	// 		Message: "failed to initiate session",
	// 		Role: "",
	// 	})
	// 	return
	// }

	defer func() {
		h.sseBroker.UnregisterClient(sessionId)
		logger.Info("sse client unregistered", zap.String("sessionId", sessionId))
	}()

	err := h.sseBroker.RegisterClient(sessionId, messageChan)

	if err != nil {
		logger.Error("register sse error: can't register sse client", zap.Error(err))
		return
	}

	logger.Info("client is registered successfully")

	// TODO: send initial event here

	err = h.sendSseEvent(rw, flusher, "session", dto.SseEvent{
		MessageId: "",
		Message:   sessionId,
		Role:      "",
	})

	if err != nil {
		logger.Error("register sse error: can't send sse event", zap.Error(err))
		return
	}

	logger.Info("session event is sent successfully")

	// Heartbeat ticker to keep connection alive
	heartbeatTicker := time.NewTicker(30 * time.Second)
	defer heartbeatTicker.Stop()

	chats, err := h.aiChatUseCase.FindRecentMessages(c.Request.Context(), sessionId, 1)

	if err != nil {
		logger.Error("ai chat usecase find recent message error", zap.Error(err))
		h.sendSseEvent(rw, flusher, "error", dto.SseEvent{
			MessageId: time.Now().String(),
			Message:   "there is something wrong in the system",
			Role:      "",
		})
		return
	}
	room, err := h.sessionRoomUseCase.FindById(c.Request.Context(), sessionId)

	if len(chats) == 0 {

		if err != nil {
			logger.Error("session room usecase find by id error", zap.Error(err))
			h.sendSseEvent(rw, flusher, "error", dto.SseEvent{
				MessageId: time.Now().String(),
				Message:   "there is something wrong in the system",
				Role:      "",
			})
			return

		}

		initialResponse := ""
		systemPrompt := ""

		switch room.RoomType {
		case "basic":
			initialResponse = "the topic is " + room.Topic + ", give me first question, that can help the user practice english. Just ask the question, don't say anything beside the question"
			systemPrompt = "Just straight to the question"
		case "roleplay":
			initialResponse = "the scenario roleplay is " + room.Topic + ", give me first question, that stimulate the roleplay that i had given. Just ask the question, don't say anything beside the question"
			systemPrompt = "Just straight to the question"
		}

		err = h.askAi(c.Request.Context(), rw, flusher, sessionId, initialResponse, systemPrompt, false)

		if err != nil {
			logger.Error("message handler ask ai method error", zap.Error(err))
			h.sendErrorSse(rw, flusher, "there is something wrong", err)
		}
	}

	for {
		select {
		case msg := <-messageChan:
			if msg.Type == "reset-message" {
				room, err = h.sessionRoomUseCase.FindById(c.Request.Context(), sessionId)
				if err != nil {
					logger.Error("session room usecase find by id error", zap.Error(err))
					h.sendSseEvent(rw, flusher, "error", dto.SseEvent{
						MessageId: time.Now().String(),
						Message:   "there is something wrong in the system",
						Role:      "",
					})
					return
				}
				h.generateFirstQuestion(c, room, rw, flusher, sessionId, logger)
				continue
			}

			audioBytes, err := base64.StdEncoding.DecodeString(msg.Message)

			if err != nil {
				logger.Error("register sse handler error", zap.Error(err))
				h.sendSseEvent(rw, flusher, "error", dto.SseEvent{
					MessageId: time.Now().String(),
					Message:   "failed to decode voice",
					Role:      "",
				})
				return
			}

			if len(audioBytes) == 0 {
				logger.Warn("received empty audio data")
				h.sendSseEvent(rw, flusher, "error", dto.SseEvent{
					MessageId: time.Now().String(),
					Message:   "audio data is empty",
					Role:      "",
				})
				return
			}

			// This is used for debugging purposes
			// timestamp := time.Now().Format("20060102_150405")
			// filename := fmt.Sprintf("audio_%s.webm", timestamp)
			// if err := os.WriteFile(filename, audioBytes, 0644); err != nil {
			// 	h.log.Error("failed to save audio file", zap.Error(err), zap.String("filename", filename))
			// } else {
			// 	h.log.Info("audio file saved", zap.String("filename", filename), zap.Int("size", len(audioBytes)))
			// }

			uploadedFileUrl, err := h.transcribeUseCase.UploadAudioFile(c.Request.Context(), audioBytes)

			if err != nil {
				logger.Error("register sse handler error on uploading audio file", zap.Error(err))
				h.sendSseEvent(rw, flusher, "error", dto.SseEvent{
					MessageId: time.Now().String(),
					Message:   "failed to transcribe voice",
					Role:      "",
				})
				return
			}

			transcribedText, err := h.transcribeUseCase.TranscribeAudio(c.Request.Context(), uploadedFileUrl)

			if err != nil {
				logger.Error("register sse handler error on transcribing audio file", zap.Error(err))
				h.sendSseEvent(rw, flusher, "error", dto.SseEvent{
					MessageId: time.Now().String(),
					Message:   "failed to transcribe voice",
					Role:      "",
				})
				return
			}

			if transcribedText == "" {
				logger.Error("register sse handler error on transcribing audio file: transcribed text is empty")
				h.sendSseEvent(rw, flusher, "error", dto.SseEvent{
					MessageId: time.Now().String(),
					Message:   "transcribed text is empty",
					Role:      "",
				})
				return
			}

			logger.Debug("transcribed text :", zap.String("text", transcribedText))

			if err := h.sendSseEvent(rw, flusher, "data", dto.SseEvent{
				MessageId: time.Now().String(),
				Message:   transcribedText,
				Role:      "user",
			}); err != nil {
				logger.Error("register sse handler error", zap.Error(err))
				return
			}

			prompt := h.aiCfg.EnglishEvaluationPrompt

			mainObjective := h.aiCfg.BasicConversationMainObjective
			mainRule := strings.ReplaceAll(h.aiCfg.BasicConversationMainRule, "{{topic}}", room.Topic)

			switch room.RoomType {
			case "roleplay", "scenario-based":
				mainObjective = h.aiCfg.RolePlayModeMainObjective
				mainRule = strings.ReplaceAll(h.aiCfg.ScenarioModeMainRule, "{{topic}}", room.Topic)
				mainRule = strings.ReplaceAll(mainRule, "{{scenario}}", room.Topic)
			}

			prompt = strings.ReplaceAll(prompt, "{{main_rule}}", mainRule)

			replacer := strings.NewReplacer("{{topic}}", room.Topic, "{{main_objective}}", mainObjective, "{{alternative_version}}", strconv.FormatBool(msg.AlternateVersion != "0"), "{{alternative_count}}", msg.AlternateVersion, "{{cultural_context}}", msg.CulturalContext, "{{paraphrase_version}}", msg.ParaphraseVersion, "{{follow_up_question}}", "true")

			logger.Debug("prompt template", zap.String("content", replacer.Replace(prompt)))

			err = h.askAi(c.Request.Context(), rw, flusher, sessionId, transcribedText, replacer.Replace(prompt), true)

			if err != nil {
				logger.Error("register sse handler error", zap.Error(err))
				return
			}
		case <-heartbeatTicker.C:

		// if connection is closed
		case <-req.Context().Done():
			logger.Info("client connection closed")
			return
		}
	}
}

func (h *SseMessageHandler) sendErrorSse(rw http.ResponseWriter, flusher http.Flusher, errorMessage string, err error) {
	h.log.Error("register sse handler error", zap.Error(err))

	h.sendSseEvent(rw, flusher, "error", dto.SseEvent{
		MessageId: time.Now().String(),
		Message:   errorMessage,
		Role:      "",
	})

}

func (h *SseMessageHandler) askAi(ctx context.Context, rw http.ResponseWriter, flusher http.Flusher, sessionId string, question string, systemPrompt string, saveRequestMessage bool) error {
	err := h.aiChatUseCase.ChatStream(ctx, sessionId, question, systemPrompt, func(id string, chunk string) error {

		if err := h.sendSseEvent(rw, flusher, "data", dto.SseEvent{
			MessageId: id,
			Message:   chunk,
			Role:      "assistant",
		}); err != nil {

			h.sendErrorSse(rw, flusher, "there is something wrong", err)
			return err
		}

		return nil
	}, func(fullSentences string) error {

		if err := h.sendSseEvent(rw, flusher, "finished", dto.SseEvent{
			MessageId: "",
			Message:   "",
			Role:      "",
		}); err != nil {
			h.sendErrorSse(rw, flusher, "there is something wrong", err)
			return err
		}

		return nil
	}, saveRequestMessage)

	if err != nil {
		h.sendErrorSse(rw, flusher, "there is something wrong", err)
		return err
	}

	return nil
}

func (h *SseMessageHandler) generateFirstQuestion(c *gin.Context, room *models.SessionRoom, rw http.ResponseWriter, flusher http.Flusher, sessionId string, logger log.Logger) {
	initialResponse := ""
	systemPrompt := ""

	switch room.RoomType {
	case "basic":
		initialResponse = "the topic is " + room.Topic + ", give me first question, that can help the user practice english. Just ask the question, don't say anything beside the question"
		systemPrompt = "Just straight to the question"
	case "roleplay", "scenario-based":
		initialResponse = "the scenario roleplay is " + room.Topic + ", give me first question, that stimulate the roleplay that i had given. Just ask the question, don't say anything beside the question"
		systemPrompt = "Just straight to the question"
	}

	if err := h.askAi(c.Request.Context(), rw, flusher, sessionId, initialResponse, systemPrompt, false); err != nil {
		logger.Error("message handler ask ai method error", zap.Error(err))
		h.sendErrorSse(rw, flusher, "there is something wrong", err)
	}
}

func (h *SseMessageHandler) SendMessage(c *gin.Context) {
	id := c.Param("id")

	var chat dto.SseChatMessageRequest

	if err := c.ShouldBindBodyWithJSON(&chat); err != nil {
		h.log.Error("send sse message handler error", zap.Error(err))
		writeError(c, err)
		return
	}

	err := h.sseBroker.SendEvent(id, chat)

	if err != nil {
		h.log.Error("send sse message handler error", zap.Error(err))
		writeError(c, err)
		return
	}
}

func (h *SseMessageHandler) sendSseEvent(w http.ResponseWriter, flusher http.Flusher, eventType string, data dto.SseEvent) error {
	jsonBytes, err := json.Marshal(data)

	if err != nil {
		return fmt.Errorf("send sse event error: %w", err)
	}

	_, err = w.Write([]byte("event: " + eventType + "\n" + "data: " + string(jsonBytes) + "\n\n"))

	if err != nil {
		return fmt.Errorf("send sse event error: %w", err)
	}

	flusher.Flush()

	return nil

}

func (h *SseMessageHandler) SendAudioMessage(c *gin.Context) {

	logger := h.initiateLogger(c.Request.Context())

	id := c.Param("id")

	alternateVersion := c.DefaultQuery("alternative-version", "0")
	culturalContext := c.DefaultQuery("cultural-context", "")
	paraphraseVersion := c.DefaultQuery("paraphrase-version", "false")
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

	chat := dto.SseChatMessageRequest{
		Message:           encoded,
		UserId:            c.GetString("userId"),
		AlternateVersion:  alternateVersion,
		CulturalContext:   culturalContext,
		ParaphraseVersion: paraphraseVersion,
		Type:              aiType,
	}

	if err := h.sseBroker.SendEvent(id, chat); err != nil {
		logger.Error("send sse audio handler error", zap.Error(err))
		writeError(c, err)
		return
	}

	c.Status(http.StatusOK)

}

