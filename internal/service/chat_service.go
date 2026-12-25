package service

import (
	"ai-tutor-backend/internal/dto"
	"context"
)

type ChatService interface {
	AddInitialQuestion(ctx context.Context, sessionId string) (string, error)
	SendToAi(ctx context.Context, userResponse, sessionId string, aiConfig *dto.AiConfigDto) (*dto.EnglishEvaluationResponseDto, error)
}