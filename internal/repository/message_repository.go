package repository

import (
	"chat_service/internal/models"
	"chat_service/internal/repository/redisclient"
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MessageRepository interface {
	GetByRoom(ctx context.Context, roomID string, offset, limit int) ([]*models.Message, error)
	GetByID(ctx context.Context, id string) (*models.Message, error)
	Create(ctx context.Context, msg *models.Message) error
	Update(ctx context.Context, messageID string, content string) error
	Delete(ctx context.Context, id, roomID string) error
}

type messageRepository struct {
	db      *pgxpool.Pool
	builder sq.StatementBuilderType
	cache   *redisclient.Cache
}

func NewMessageRepository(db *pgxpool.Pool, cache *redisclient.Cache) MessageRepository {
	return &messageRepository{
		db:      db,
		builder: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
		cache:   cache,
	}
}

func (r *messageRepository) GetByRoom(ctx context.Context, roomID string, offset, limit int) ([]*models.Message, error) {
	cachedMessages, err := r.cache.GetMessagesByRoom(ctx, roomID, offset, limit)
	if err == nil && len(cachedMessages) > 0 {
		return cachedMessages, nil
	}

	query, args, err := r.builder.Select("id", "room_id", "sender_id", "content", "created_at").
		From("messages").
		Where(sq.Eq{"room_id": roomID}).
		OrderBy("created_at DESC").
		Offset(uint64(offset)).
		Limit(uint64(limit)).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	messages := make([]*models.Message, 0)
	for rows.Next() {
		m := &models.Message{}
		if err := rows.Scan(&m.ID, &m.RoomID, &m.SenderID, &m.Content, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to scan rows: %w", err)
	}

	for _, message := range messages {
		_ = r.cache.CreateMessage(ctx, message)
	}

	return messages, nil
}

func (r *messageRepository) GetByID(ctx context.Context, id string) (*models.Message, error) {
	cachedMessage, err := r.cache.GetMessageByID(ctx, id)
	if err == nil && cachedMessage != nil {
		return cachedMessage, nil
	}

	query, args, err := r.builder.Select("id", "room_id", "sender_id", "content", "created_at").
		From("messages").
		Where(sq.Eq{"id": id}).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	m := &models.Message{}
	row := r.db.QueryRow(ctx, query, args...)
	if err := row.Scan(&m.ID, &m.RoomID, &m.SenderID, &m.Content, &m.CreatedAt); err != nil {
		return nil, fmt.Errorf("failed to scan row: %w", err)
	}

	_ = r.cache.CreateMessage(ctx, m)

	return m, nil
}

func (r *messageRepository) Create(ctx context.Context, msg *models.Message) error {
	query, args, err := r.builder.Insert("messages").
		Columns("id", "room_id", "sender_id", "content", "created_at").
		Values(msg.ID, msg.RoomID, msg.SenderID, msg.Content, msg.CreatedAt).
		ToSql()

	if err != nil {
		return fmt.Errorf("failed to build query: %w", err)
	}

	_, err = r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}

	return r.cache.CreateMessage(ctx, msg)
}

func (r *messageRepository) Update(ctx context.Context, messageID string, content string) error {
	query, args, err := r.builder.Update("messages").
		Set("content", content).
		Where(sq.Eq{"id": messageID}).
		ToSql()

	if err != nil {
		return fmt.Errorf("failed to build query: %w", err)
	}

	_, err = r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}
	return r.cache.UpdateMessage(ctx, messageID, content)
}

func (r *messageRepository) Delete(ctx context.Context, id, roomID string) error {
	query, args, err := r.builder.Delete("messages").
		Where(sq.Eq{"id": id}).
		ToSql()

	if err != nil {
		return fmt.Errorf("failed to build query: %w", err)
	}

	_, err = r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}
	return r.cache.DeleteMessage(ctx, id, roomID)
}
