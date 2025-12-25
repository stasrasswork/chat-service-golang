package service

import (
	"chat_service/internal/models"
	"chat_service/internal/repository"
	"context"
	"fmt"

	"chat_service/pkg/logger"
)

type MemberService struct {
	memberRepo repository.MemberRepository
	roomRepo   repository.RoomRepository
}

func NewMemberService(memberRepository repository.MemberRepository, roomRepository repository.RoomRepository) *MemberService {
	return &MemberService{
		memberRepo: memberRepository,
		roomRepo:   roomRepository,
	}
}

func (s *MemberService) GetRoomMembers(ctx context.Context, roomId string) ([]*models.Member, error) {
	if roomId == "" {
		return nil, fmt.Errorf("roomId is required")
	}

	lg := logger.GetLoggerFromContext(ctx)
	lg.Debug(ctx, "getting room members", "roomID", roomId)

	_, err := s.roomRepo.GetByID(ctx, roomId)
	if err != nil {
		lg.Error(ctx, "failed to get room", "roomID", roomId, "error", err)
		return nil, fmt.Errorf("failed to get room by id: %w", err)
	}

	members, err := s.memberRepo.GetAllByRoom(ctx, roomId)
	if err != nil {
		lg.Error(ctx, "failed to get members", "roomID", roomId, "error", err)
		return nil, fmt.Errorf("failed to get members: %w", err)
	}
	lg.Debug(ctx, "members retrieved", "roomID", roomId, "count", len(members))
	return members, nil
}

func (s *MemberService) AddRoomMember(ctx context.Context, roomID, userID string) error {
	if roomID == "" {
		return fmt.Errorf("roomId is required")
	}
	if userID == "" {
		return fmt.Errorf("userId is required")
	}

	lg := logger.GetLoggerFromContext(ctx)
	lg.Debug(ctx, "adding room member", "roomID", roomID, "userID", userID)

	_, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		lg.Error(ctx, "failed to get room", "roomID", roomID, "error", err)
		return fmt.Errorf("failed to get room by id: %w", err)
	}

	exists, err := s.memberRepo.Exists(ctx, roomID, userID)
	if err != nil {
		lg.Error(ctx, "failed to check member existence", "roomID", roomID, "userID", userID, "error", err)
		return fmt.Errorf("failed to check member existence: %w", err)
	}
	if exists {
		lg.Warn(ctx, "user already member", "roomID", roomID, "userID", userID)
		return fmt.Errorf("user is already a member of this room")
	}

	member := &models.Member{
		RoomID: roomID,
		UserID: userID,
	}
	err = s.memberRepo.Add(ctx, member)
	if err != nil {
		lg.Error(ctx, "failed to add member", "roomID", roomID, "userID", userID, "error", err)
		return fmt.Errorf("failed to add member: %w", err)
	}
	lg.Info(ctx, "member added", "roomID", roomID, "userID", userID)
	return nil
}

func (s *MemberService) RemoveRoomMember(ctx context.Context, roomID, userID string) error {
	if roomID == "" {
		return fmt.Errorf("roomId is required")
	}
	if userID == "" {
		return fmt.Errorf("userId is required")
	}

	lg := logger.GetLoggerFromContext(ctx)
	lg.Debug(ctx, "removing room member", "roomID", roomID, "userID", userID)

	_, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		lg.Error(ctx, "failed to get room", "roomID", roomID, "error", err)
		return fmt.Errorf("failed to get room by id: %w", err)
	}

	exists, err := s.memberRepo.Exists(ctx, roomID, userID)
	if err != nil {
		lg.Error(ctx, "failed to check member existence", "roomID", roomID, "userID", userID, "error", err)
		return fmt.Errorf("failed to check member existence: %w", err)
	}
	if !exists {
		lg.Warn(ctx, "user not a member", "roomID", roomID, "userID", userID)
		return fmt.Errorf("user is not a member of this room")
	}

	member := &models.Member{
		RoomID: roomID,
		UserID: userID,
	}
	err = s.memberRepo.Remove(ctx, member)
	if err != nil {
		lg.Error(ctx, "failed to remove member", "roomID", roomID, "userID", userID, "error", err)
		return fmt.Errorf("failed to remove member: %w", err)
	}
	lg.Info(ctx, "member removed", "roomID", roomID, "userID", userID)
	return nil
}
