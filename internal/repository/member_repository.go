package repository

import (
	"chat_service/internal/models"
	"chat_service/internal/repository/redisclient"
	"context"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MemberRepository interface {
	GetAllByRoom(ctx context.Context, roomID string) ([]*models.Member, error)
	Exists(ctx context.Context, roomID, userID string) (bool, error)
	Add(ctx context.Context, member *models.Member) error
	Remove(ctx context.Context, member *models.Member) error
}

type memberRepository struct {
	db      *pgxpool.Pool
	builder sq.StatementBuilderType
	cache   *redisclient.Cache
}

func NewMemberRepository(db *pgxpool.Pool, cache *redisclient.Cache) MemberRepository {
	return &memberRepository{
		db:      db,
		builder: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
		cache:   cache,
	}
}

func (r *memberRepository) GetAllByRoom(ctx context.Context, roomID string) ([]*models.Member, error) {
	members, err := r.cache.GetAllMembersByRoom(ctx, roomID)
	if err == nil && len(members) > 0 {
		return members, nil
	}
	query, args, err := r.builder.Select("room_id", "user_id").
		From("members").
		Where(sq.Eq{"room_id": roomID}).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	result := make([]*models.Member, 0)
	for rows.Next() {
		var member models.Member
		if err := rows.Scan(&member.RoomID, &member.UserID); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		result = append(result, &member)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to scan rows: %w", err)
	}

	for _, member := range result {
		_ = r.cache.AddMember(ctx, member)
	}

	return result, nil
}

func (r *memberRepository) Exists(ctx context.Context, roomID, userID string) (bool, error) {
	query, args, err := r.builder.Select("1").
		From("members").
		Where(sq.Eq{"room_id": roomID, "user_id": userID}).
		Limit(1).
		ToSql()

	if err != nil {
		return false, fmt.Errorf("failed to build query: %w", err)
	}

	var exists int
	err = r.db.QueryRow(ctx, query, args...).Scan(&exists)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("failed to check member existence: %w", err)
	}
	return true, nil
}

func (r *memberRepository) Add(ctx context.Context, member *models.Member) error {
	query, args, err := r.builder.Insert("members").
		Columns("room_id", "user_id").
		Values(member.RoomID, member.UserID).
		ToSql()

	if err != nil {
		return fmt.Errorf("failed to build query: %w", err)
	}
	_, err = r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}

	_ = r.cache.AddMember(ctx, member)

	return nil
}

func (r *memberRepository) Remove(ctx context.Context, member *models.Member) error {
	query, args, err := r.builder.Delete("members").
		Where(sq.Eq{"room_id": member.RoomID, "user_id": member.UserID}).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build query: %w", err)
	}
	_, err = r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}

	if err := r.cache.RemoveMember(ctx, member); err != nil {
	}

	return nil
}
