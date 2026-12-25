package supabs

import (
	"ai-tutor-backend/internal/apperr"
	"ai-tutor-backend/internal/log"
	"ai-tutor-backend/internal/models"
	"context"
	"encoding/json"
	
	"fmt"
	"time"

	
)

type SessionRoomRepository struct {
	spbase SupabaseClient
	logger log.Logger
}

func NewSessionRoomRepository(spbase SupabaseClient, logger log.Logger) *SessionRoomRepository {
	return &SessionRoomRepository{
		spbase:spbase,
		logger: logger,
	}
}

func (s *SessionRoomRepository) CreateSessionRoom(ctx context.Context, userId, roomType, icon, topic, detailedContext string) (string, error) {
	client, err := s.spbase.GetClient(ctx)

	if err != nil {
		return "", apperr.Internal(fmt.Errorf("supabase session room repository create session room method error: %w", err))
	}

	data, _, err := client.From("session_rooms").Insert(models.SessionRoom{
		RoomType: roomType,
		DetailedContext: detailedContext,
		UserId: userId,
		Topic: topic,
		Icon: icon,
		CreatedAt: time.Now(),
	}, false, "", "representation", "").Single().Execute()
	
	if err != nil {
		return "", apperr.Internal(fmt.Errorf("session room repository create method error: %w", err))
	}

	var result struct {
		ID string `json:"id"`
	}
	
	if err := json.Unmarshal(data, &result); err != nil {
		return "", apperr.Internal(fmt.Errorf("session room repository create method error: %w", err))
	}

	return result.ID, nil 
}

func (s *SessionRoomRepository) FindById(ctx context.Context, id string) (*models.SessionRoom, error) {
	client, err := s.spbase.GetClient(ctx)

	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("supabase session room repository find by id method error: %w", err))
	}

	var room models.SessionRoom

	_, err = client.From("session_rooms").Select("*", "", false).Eq("id", id).Single().ExecuteTo(&room)

	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("session room repository find by id method error: %w", err))
	}

	return &room, nil 


}

func (s *SessionRoomRepository) FindAllByUserIdAndRoomType(ctx context.Context, userId, roomType string) ([]*models.SessionRoom, error) {
	client, err := s.spbase.GetClient(ctx)

	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("supabase session room repository find all by user id and room type method error: %w", err))
	}

	var rooms []*models.SessionRoom

	_, err = client.From("session_rooms").Select("*", "", false).Eq("user_id", userId).Eq("room_type", roomType).ExecuteTo(&rooms)

	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("session room repository find all by user id and room type method error: %w", err))
	}

	return rooms, nil 

}

func (s *SessionRoomRepository) DeleteById(ctx context.Context, id string) error {
	client, err := s.spbase.GetClient(ctx)

	if err != nil {
		return apperr.Internal(fmt.Errorf("supabase session room repository delete by id method error: %w", err))
	}

	_, _, err = client.From("session_rooms").Delete("minimal", "").Eq("id", id).Execute()

	if err != nil {
		return apperr.Internal(fmt.Errorf("session room repository delete by id method error: %w", err))
	}

	return nil
}
