package repository

import (
	"chat_service/internal/models"
	"chat_service/internal/repository/redisclient"
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RoomRepository interface {
	GetAll(ctx context.Context) ([]*models.Room, error)
	GetByID(ctx context.Context, id string) (*models.Room, error)
	Create(ctx context.Context, room *models.Room) error
	Update(ctx context.Context, room *models.Room) error
	Delete(ctx context.Context, id string) error
}

type roomRepository struct {
	db      *pgxpool.Pool
	builder sq.StatementBuilderType
	cache   *redisclient.Cache
}

func NewRoomRepository(db *pgxpool.Pool, cache *redisclient.Cache) RoomRepository {
	return &roomRepository{
		db:      db,
		builder: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
		cache:   cache,
	}
}

func (r *roomRepository) GetAll(ctx context.Context) ([]*models.Room, error) {
	cachedRooms, err := r.cache.GetAllRooms(ctx)
	if err == nil && len(cachedRooms) > 0 {
		return cachedRooms, nil
	}

	query, args, err := r.builder.Select("id", "name", "created_at").
		From("rooms").
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	rooms := make([]*models.Room, 0)
	for rows.Next() {
		var room models.Room
		if err := rows.Scan(&room.ID, &room.Name, &room.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		rooms = append(rooms, &room)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to scan rows: %w", err)
	}

	for _, room := range rooms {
		_ = r.cache.CreateRoom(ctx, room)
	}

	return rooms, nil
}

func (r *roomRepository) GetByID(ctx context.Context, id string) (*models.Room, error) {
	cachedRoom, err := r.cache.GetRoomByID(ctx, id)
	if err == nil && cachedRoom != nil {
		return cachedRoom, nil
	}

	query, args, err := r.builder.Select("id", "name", "created_at").
		From("rooms").
		Where(sq.Eq{"id": id}).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	row := r.db.QueryRow(ctx, query, args...)
	var room models.Room
	if err := row.Scan(&room.ID, &room.Name, &room.CreatedAt); err != nil {
		return nil, fmt.Errorf("failed to scan row: %w", err)
	}
	_ = r.cache.CreateRoom(ctx, &room)
	return &room, nil
}

func (r *roomRepository) Create(ctx context.Context, room *models.Room) error {
	query, args, err := r.builder.Insert("rooms").
		Columns("id", "name", "created_at").
		Values(room.ID, room.Name, room.CreatedAt).
		ToSql()

	if err != nil {
		return fmt.Errorf("failed to build query: %w", err)
	}

	if _, err := r.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}
	return r.cache.CreateRoom(ctx, room)
}

func (r *roomRepository) Update(ctx context.Context, room *models.Room) error {
	query, args, err := r.builder.Update("rooms").
		Set("name", room.Name).
		Where(sq.Eq{"id": room.ID}).
		ToSql()

	if err != nil {
		return fmt.Errorf("failed to build query: %w", err)
	}

	if _, err := r.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}
	return r.cache.UpdateRoom(ctx, room)
}

func (r *roomRepository) Delete(ctx context.Context, id string) error {
	query, args, err := r.builder.Delete("rooms").
		Where(sq.Eq{"id": id}).
		ToSql()

	if err != nil {
		return fmt.Errorf("failed to build query: %w", err)
	}

	if _, err := r.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}
	return r.cache.DeleteRoom(ctx, id)
}
