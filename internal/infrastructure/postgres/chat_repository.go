package postgres

import (
	"ai-tutor-backend/internal/apperr"
	"ai-tutor-backend/internal/log"
	"ai-tutor-backend/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type ChatRepository struct {
	db *pgxpool.Pool
	logger log.Logger
}

func NewChatRepository(db *pgxpool.Pool, logger log.Logger) *ChatRepository {
	return &ChatRepository{
		db: db,
		logger: logger,
	}
}

func (c *ChatRepository) FindRecentMessages(ctx context.Context, sessionId string , numLastMessages int32) ([]*models.Chat, error){
	// sub is subquery
	// basically gets the first $2 messages, then sort it on descending order
	// then sort it once again on ascending order
	query := `
		SELECT * FROM (
			SELECT * FROM chats 
			WHERE session_room_id = $1 
			ORDER BY created_at DESC 
			LIMIT $2
		) sub
		ORDER BY created_at ASC
	`

	rows, err := c.db.Query(ctx, query, sessionId, numLastMessages)

	if err != nil {
		return nil, fmt.Errorf("chat repository find recent messages error: %w", err)
	}

	defer rows.Close()

	result := []*models.Chat{}

	for rows.Next() {
		var chat models.Chat

		if err := rows.Scan(&chat.ID, &chat.Message, &chat.SessionRoomId, &chat.ReceivedTime, &chat.CreatedAt, &chat.UpdatedAt, &chat.Role); err != nil {
			return nil, fmt.Errorf("chat repository find recent messages error: %w", err)
		}

		result = append(result, &chat)
	}



	return result, nil


}

func (c *ChatRepository) FindByRoomType(ctx context.Context, roomType string) ([]*models.Chat, error) {
	query := `SELECT * FROM chats c INNER JOIN session_rooms sr ON c.session_room_id = sr.id WHERE sr.room_type_id = $1`
	
	rows, err := c.db.Query(ctx, query, roomType)

	if err != nil {
		return nil, fmt.Errorf("chat repository FindByRoomType function: %w", err) 
	}

	defer rows.Close()

	var out []*models.Chat

	for rows.Next(){
		var m models.Chat
		if err := rows.Scan(&m.ID, &m.Message, &m.ReceivedTime, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, fmt.Errorf("chat repository FindByRoomType function scan: %w", err) 
		}
		out = append(out, &m)
	}



	return out, nil  

}

func (c *ChatRepository) Create(ctx context.Context, chat *models.Chat) error {
	c.logger.Debug("Creating chat message", zap.String("message", chat.Message))
	
	query := `INSERT INTO chats (message, session_room_id, role, received_time, created_at, updated_at) 
	          VALUES ($1, $2, $3, NOW(), NOW(), NOW())`
	_, err := c.db.Exec(ctx, query, chat.Message,  chat.SessionRoomId, chat.Role)
	c.logger.Debug("Executed chat insert query", zap.Error(err))
	if err != nil {
		return apperr.Internal(fmt.Errorf("chat repository create function: %w", err)) 
	}

	return nil 

}

func (c *ChatRepository) DeleteAllMessages(ctx context.Context, sessionId, newDetailedContext string, ignoreFirstMessage bool) error {
	var query string 

	tx, err := c.db.BeginTx(ctx, pgx.TxOptions{})

	if err != nil {
		return apperr.Internal(fmt.Errorf("chat repository delete all messages function (when initiate transaction): %w", err))
	}

	defer func() error{
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			return apperr.Internal(fmt.Errorf("chat repository delete all messages function (during transactions): %w", err))
		}
		
		if err != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone){
				return apperr.Internal(fmt.Errorf("chat repository delete all messages function (during transactions): %w", err))
			}
		}

		return nil 
	}() 

	if ignoreFirstMessage {
		query = "DELETE FROM chats WHERE session_room_id = $1 AND id != (SELECT id FROM chats WHERE session_room_id = $1 ORDER BY created_at ASC LIMIT 1)"
	}else {
		query = "DELETE FROM chats WHERE session_room_id = $1"
	}
	
	_, err = tx.Exec(ctx, query, sessionId)

	c.logger.Debug("Executed delete all messages query", zap.Error(err))

	if err != nil {
		return apperr.Internal(fmt.Errorf("chat repository delete all messages function: %w", err) )
	}

	if newDetailedContext != "" {
		query = "UPDATE session_rooms SET detailed_context = $1 WHERE id = $2"
		_, err = tx.Exec(ctx, query, newDetailedContext, sessionId)
		c.logger.Debug("Executed update session room detailed context query", zap.Error(err))
	}

	if err := tx.Commit(ctx); err != nil {
		return apperr.Internal(fmt.Errorf("chat repository error: %w", err) )
	}

	return nil 
}