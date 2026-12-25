package infrastructure

import (
	"ai-tutor-backend/internal/models"
	"context"
)

type AiChatClient interface {
	ChatStream(ctx context.Context, systemPrompt string, messages []*models.Chat, onChunk func(string) error, onFinish func(string) error) error
	AskQuestion(ctx context.Context, systemPrompt, userResponse, aiResponse string) (string, error)
	GenerateAnswer(ctx context.Context, systemPrompt, userResponse string, recentMessages []*models.Chat) (string, error)
	GenerateAnswerWithStructuredOutput(ctx context.Context, systemPrompt, userResponse string, recentMessages []*models.Chat, schemaName string, schema map[string]any, destination any) error
}
