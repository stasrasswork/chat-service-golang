package service

import (
	"chat_service/internal/models"
	"chat_service/internal/repository"
	"context"
	"fmt"
	"time"

	"chat_service/pkg/logger"

	"github.com/google/uuid"
)

type RoomService struct {
	roomRepo repository.RoomRepository
}

func NewRoomService(roomRepository repository.RoomRepository) *RoomService {
	return &RoomService{
		roomRepo: roomRepository,
	}
}

func (s *RoomService) GetAllRooms(ctx context.Context) ([]*models.Room, error) {
	return s.roomRepo.GetAll(ctx)
}

func (s *RoomService) GetRoomByID(ctx context.Context, id string) (*models.Room, error) {
	return s.roomRepo.GetByID(ctx, id)
}

func (s *RoomService) CreateRoom(ctx context.Context, name string) (*models.Room, error) {
	if name == "" {
		return nil, fmt.Errorf("room name is required")
	}
	if len(name) > 255 {
		return nil, fmt.Errorf("room name too long, max 255 characters")
	}

	lg := logger.GetLoggerFromContext(ctx)
	lg.Debug(ctx, "creating room", "name", name)

	room := &models.Room{
		Name:      name,
		ID:        uuid.NewString(),
		CreatedAt: time.Now(),
	}
	err := s.roomRepo.Create(ctx, room)
	if err != nil {
		lg.Error(ctx, "failed to create room", "name", name, "error", err)
		return nil, fmt.Errorf("failed to create room: %w", err)
	}
	lg.Info(ctx, "room created", "roomID", room.ID, "name", name)
	return room, nil
}

func (s *RoomService) DeleteRoom(ctx context.Context, roomID string) error {
	if roomID == "" {
		return fmt.Errorf("invalid room id")
	}

	_, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return fmt.Errorf("failed to delete room: %w", err)
	}
	if err := s.roomRepo.Delete(ctx, roomID); err != nil {
		return fmt.Errorf("failed to delete room: %w", err)
	}
	return nil
}

func (s *RoomService) UpdateRoom(ctx context.Context, name, roomID string) (*models.Room, error) {
	if roomID == "" {
		return nil, fmt.Errorf("invalid room id")
	}
	if name == "" {
		return nil, fmt.Errorf("invalid name")
	}

	_, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to update room: %w", err)
	}

	room := &models.Room{
		Name: name,
		ID:   roomID,
	}
	if err := s.roomRepo.Update(ctx, room); err != nil {
		return nil, fmt.Errorf("failed to update room: %w", err)
	}
	return room, nil
}
