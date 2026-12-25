package usecase

import (
	"ai-tutor-backend/internal/log"
	"ai-tutor-backend/internal/models"
	"ai-tutor-backend/internal/service"
	"context"
	"fmt"
)

type AiSseChatUseCase struct {
	chatService service.SseChatService
	logger      log.Logger
}

func NewAiSseChatUseCase(chatService service.SseChatService, logger log.Logger) *AiSseChatUseCase {
	return &AiSseChatUseCase{
		chatService: chatService,
		logger:      logger,
	}
}

func (u *AiSseChatUseCase) FindRecentMessages(ctx context.Context, sessionId string, numLastMessages int32) ([]*models.Chat, error) {
	return u.chatService.FindRecentMessages(ctx, sessionId, numLastMessages)
}

func (u *AiSseChatUseCase) ChatStream(ctx context.Context, sessionId string, message string, systemPrompt string, onChunk func(id string, chunk string) error, onFinish func(string) error, saveRequestMessage bool) error {
	err := u.chatService.ChatStream(ctx, sessionId, message, systemPrompt, onChunk, onFinish, saveRequestMessage)
	if err != nil {
		return fmt.Errorf("ai chat usecase chat stream: %w", err)
	}
	return nil
}