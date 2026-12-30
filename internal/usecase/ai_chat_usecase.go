package usecase

import (
	"ai-tutor-backend/internal/dto"
	"ai-tutor-backend/internal/log"
	"ai-tutor-backend/internal/service"
	"context"
	"fmt"
)

type AiChatUseCase struct {
	chatService service.ChatService
	logger      log.Logger
}

func NewAiChatUseCase(chatService service.ChatService, logger log.Logger) *AiChatUseCase {
	return &AiChatUseCase{
		chatService: chatService,
		logger:      logger,
	}
}

func (s *AiChatUseCase) AddInitialQuestion(ctx context.Context, sessionId string) (string, error){
	question, err := s.chatService.AddInitialQuestion(ctx, sessionId)

	if err != nil {
		return "", fmt.Errorf("ai chat use case add initial question error: %w", err)
	}

	return question, nil
}

func (s *AiChatUseCase) SendToAi(ctx context.Context, userResponse, sessionId string, aiConfig *dto.AiConfigDto) (*dto.EnglishEvaluationResponseDto, error){
	response, err := s.chatService.SendEncodedAudioToAi(ctx, userResponse, sessionId, aiConfig)

	if err != nil {
		return nil, fmt.Errorf("ai chat use case send to ai error: %w", err)
	}

	return response, nil
	
}	