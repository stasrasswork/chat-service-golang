package service

import (
	"chat_service/internal/models"
	"chat_service/internal/repository"
	"context"
	"errors"
	"fmt"
	"time"

	"chat_service/pkg/logger"

	"github.com/google/uuid"
)

type MessageService struct {
	messageRepo repository.MessageRepository
	roomRepo    repository.RoomRepository
	memberRepo  repository.MemberRepository
}

func NewMessageService(messageRepo repository.MessageRepository, roomRepo repository.RoomRepository, memberRepo repository.MemberRepository) *MessageService {
	return &MessageService{
		messageRepo: messageRepo,
		roomRepo:    roomRepo,
		memberRepo:  memberRepo,
	}
}

func (s *MessageService) GetMessages(ctx context.Context, roomID string, offset, limit int) ([]*models.Message, error) {
	if roomID == "" {
		return nil, errors.New("roomID is required")
	}

	lg := logger.GetLoggerFromContext(ctx)
	lg.Debug(ctx, "getting messages", "roomID", roomID, "offset", offset, "limit", limit)

	_, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		lg.Error(ctx, "failed to get room", "roomID", roomID, "error", err)
		return nil, fmt.Errorf("failed to get message by room id: %w", err)
	}
	messages, err := s.messageRepo.GetByRoom(ctx, roomID, offset, limit)
	if err != nil {
		lg.Error(ctx, "failed to get messages", "roomID", roomID, "error", err)
		return nil, fmt.Errorf("failed to get message by room id: %w", err)
	}
	lg.Debug(ctx, "messages retrieved", "count", len(messages))
	return messages, nil
}

func (s *MessageService) SendMessage(ctx context.Context, roomID, senderID, content string) (*models.Message, error) {
	if roomID == "" {
		return nil, fmt.Errorf("roomID is required")
	}
	if senderID == "" {
		return nil, fmt.Errorf("senderID is required")
	}
	if content == "" {
		return nil, fmt.Errorf("content is required")
	}
	if len(content) > 10000 {
		return nil, fmt.Errorf("content too long, max 10000 characters")
	}

	lg := logger.GetLoggerFromContext(ctx)
	lg.Debug(ctx, "sending message", "roomID", roomID, "senderID", senderID)

	// Check if room exists
	_, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		lg.Error(ctx, "failed to get room", "roomID", roomID, "error", err)
		return nil, fmt.Errorf("failed to get room: %w", err)
	}

	// Check if sender is a member of the room
	exists, err := s.memberRepo.Exists(ctx, roomID, senderID)
	if err != nil {
		lg.Error(ctx, "failed to check member existence", "roomID", roomID, "senderID", senderID, "error", err)
		return nil, fmt.Errorf("failed to check member existence: %w", err)
	}
	if !exists {
		lg.Warn(ctx, "sender is not a member of the room", "roomID", roomID, "senderID", senderID)
		return nil, fmt.Errorf("sender is not a member of this room")
	}

	message := &models.Message{
		ID:        uuid.NewString(),
		RoomID:    roomID,
		SenderID:  senderID,
		Content:   content,
		CreatedAt: time.Now(),
	}

	if err := s.messageRepo.Create(ctx, message); err != nil {
		lg.Error(ctx, "failed to create message", "messageID", message.ID, "error", err)
		return nil, fmt.Errorf("failed to create message: %w", err)
	}
	lg.Info(ctx, "message sent", "messageID", message.ID, "roomID", roomID)
	return message, nil
}

func (s *MessageService) DeleteMessage(ctx context.Context, messageID string) error {
	if messageID == "" {
		return fmt.Errorf("messageID is required")
	}

	lg := logger.GetLoggerFromContext(ctx)
	lg.Debug(ctx, "deleting message", "messageID", messageID)

	message, err := s.messageRepo.GetByID(ctx, messageID)
	if err != nil {
		lg.Error(ctx, "failed to get message", "messageID", messageID, "error", err)
		return fmt.Errorf("failed to get message: %w", err)
	}

	if err := s.messageRepo.Delete(ctx, messageID, message.RoomID); err != nil {
		lg.Error(ctx, "failed to delete message", "messageID", messageID, "error", err)
		return fmt.Errorf("failed to delete message: %w", err)
	}
	lg.Info(ctx, "message deleted", "messageID", messageID)
	return nil
}

func (s *MessageService) UpdateMessage(ctx context.Context, messageID, content string) (*models.Message, error) {
	if messageID == "" {
		return nil, fmt.Errorf("messageID is required")
	}
	if content == "" {
		return nil, fmt.Errorf("content is required")
	}
	if len(content) > 10000 {
		return nil, fmt.Errorf("content too long, max 10000 characters")
	}

	lg := logger.GetLoggerFromContext(ctx)
	lg.Debug(ctx, "updating message", "messageID", messageID)

	message, err := s.messageRepo.GetByID(ctx, messageID)
	if err != nil {
		lg.Error(ctx, "failed to get message", "messageID", messageID, "error", err)
		return nil, fmt.Errorf("failed to get message: %w", err)
	}

	if err := s.messageRepo.Update(ctx, messageID, content); err != nil {
		lg.Error(ctx, "failed to update message", "messageID", messageID, "error", err)
		return nil, fmt.Errorf("failed to update message: %w", err)
	}

	message.Content = content
	lg.Info(ctx, "message updated", "messageID", messageID)
	return message, nil
}
