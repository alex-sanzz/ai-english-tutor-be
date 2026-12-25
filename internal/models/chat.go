package models

import (
	"ai-tutor-backend/internal/dto"
	"time"
)

type Chat struct {
	ID      string `json:"id,omitempty"`
	Message string `json:"message"`
	SessionRoomId string `json:"session_room_id"`
	Role string `json:"role"`
	Evaluation *dto.EnglishEvaluationResponseDto `json:"evaluation"`
	ReceivedTime    time.Time `json:"received_time"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}