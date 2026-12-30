package supabs

import (
	"ai-tutor-backend/internal/apperr"
	"ai-tutor-backend/internal/log"
	"ai-tutor-backend/internal/models"
	"context"
	"encoding/json"
	"fmt"

	"github.com/supabase-community/postgrest-go"
)

type chatRepository struct {
	spbase SupabaseClient
	logger log.Logger
}

func NewChatRepository(spbase SupabaseClient, logger log.Logger) *chatRepository {
	return &chatRepository{
		spbase: spbase,
		logger: logger,
	}
}

func (r *chatRepository) Create(ctx context.Context, c *models.Chat) error {

	client, err := r.spbase.GetClient(ctx)

	if err != nil {
		return apperr.Internal(fmt.Errorf("supabase chat repository create method error: %w", err))
	}

	// if you want to return inserted data, set "representation" instead of "minimal" for returning
	_, _, err = client.From("chats").Insert(c, false, "", "minimal", "").Execute()
	if err != nil {
		return apperr.Internal(fmt.Errorf("supabase chat repository create method error: %w", err))
	}

	return nil
}

func (r *chatRepository) CreateBulk(ctx context.Context, c []*models.Chat) error {

	client, err := r.spbase.GetClient(ctx)

	if err != nil {
		return apperr.Internal(fmt.Errorf("supabase chat repository create bulk method error: %w", err))
	}

	// if you want to return inserted data, set "representation" instead of "minimal" for returning
	_, _, err = client.From("chats").Insert(c, false, "", "minimal", "").Execute()

	if err != nil {
		return apperr.Internal(fmt.Errorf("supabase chat repository create bulk method error: %w", err))
	}
	return nil
}

func (r *chatRepository) FindByRoomType(ctx context.Context, roomType string) ([]*models.Chat, error) {

	client, err := r.spbase.GetClient(ctx)

	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("supabase chat repository find by room type method error: %w", err))
	}

	var chats []*models.Chat

	_, err = client.From("chats").Select("*", "", false).Eq("room_type_id", roomType).ExecuteTo(&chats)

	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("supabase chat repository find by room type method error: %w", err))
	}
	return chats, nil

}

func (r *chatRepository) CheckIfExist(ctx context.Context, sessionRoomId string) (bool, error) {
	client, err := r.spbase.GetClient(ctx)

	if err != nil {
		return false, apperr.Internal(fmt.Errorf("supabase chat repository check if exist method error: %w", err))
	}

	data := client.Rpc("check_if_the_session_room_has_empty_message", "", map[string]interface{}{
		"p_session_room_id": sessionRoomId,
	})

	var exist bool

	if err := json.Unmarshal([]byte(data), &exist); err != nil {
		return false, apperr.Internal(fmt.Errorf("supabase chat repository check if exist method error (json unmarsha;): %w", err))
	}

	return exist, nil

}
func (r *chatRepository) FindRecentMessagesWithCursor(ctx context.Context, sessionId, cursor string, numMessages int32) ([]*models.Chat, error) {

	client, err := r.spbase.GetClient(ctx)

	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("supabase chat repository find recent messages with cursor method error: %w", err))
	}

	var chats []*models.Chat

	q := client.From("chats").Select("*", "", false).Eq("session_room_id", sessionId)

	if cursor != "" {
		// This is equivalent to AND (created_at < cursor_created_at OR created_at = cursor_created_at)
		q = q.Or(fmt.Sprintf("created_at.lt.%s,and(created_at.eq.%s)", cursor, cursor), "")
	}

	_, err = q.Order("created_at", &postgrest.OrderOpts{
		Ascending: false,
	}).Limit(25, "").ExecuteTo(&chats)

	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("supabase find recent messages with cursor method error: %w", err))
	}

	return chats, nil
}

func (r *chatRepository) FindRecentMessages(ctx context.Context, sessionId string, numMessages int32) ([]*models.Chat, error) {

	client, err := r.spbase.GetClient(ctx)

	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("supabase chat repository find recent messages with cursor method error: %w", err))
	}

	var chats []*models.Chat

	_, err = client.From("chats").Select("*", "", false).Eq("session_room_id", sessionId).Order("created_at", &postgrest.OrderOpts{
		Ascending: false,
	}).Limit(25, "").ExecuteTo(&chats)

	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("supabase chat repository find recent messages method error: %w", err))
	}


	return chats, nil
}

func (r *chatRepository) DeleteAllMessages(ctx context.Context, sessionId, newDetailedContext string, ignoreFirstMessage bool) error {
	// client, err := r.spbase.GetClient(ctx)

	// if err != nil {
	// 	return apperr.Internal(fmt.Errorf("supabase chat repository delete all messages method error: %w", err))
	// }

	// _, _, err = client.From("chats").Delete("minimal", "").Eq("session_room_id", sessionId).Execute()

	// if err != nil {
	// 	return apperr.Internal(fmt.Errorf("supabase chat repository delete all messages method error: %w", err))
	// }

	// return nil
	return nil
}
