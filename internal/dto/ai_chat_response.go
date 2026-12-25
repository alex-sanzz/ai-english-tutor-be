package dto

import "time"

type AiChatResponse struct {
	Message    string                        `json:"message"`
	Role       string                        `json:"role"`
	Evaluation *EnglishEvaluationResponseDto `json:"evaluation"`
	CreatedAt  time.Time                     `json:"created_at"`
}