package service

import (
	"chat_service/internal/models"
	"context"
	"errors"
	"testing"
)

type mockRoomRepository struct {
	getAllFunc  func(ctx context.Context) ([]*models.Room, error)
	getByIDFunc func(ctx context.Context, id string) (*models.Room, error)
	createFunc  func(ctx context.Context, room *models.Room) error
	updateFunc  func(ctx context.Context, room *models.Room) error
	deleteFunc  func(ctx context.Context, id string) error
}

func (m *mockRoomRepository) GetAll(ctx context.Context) ([]*models.Room, error) {
	if m.getAllFunc != nil {
		return m.getAllFunc(ctx)
	}
	return nil, nil
}

func (m *mockRoomRepository) GetByID(ctx context.Context, id string) (*models.Room, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *mockRoomRepository) Create(ctx context.Context, room *models.Room) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, room)
	}
	return nil
}

func (m *mockRoomRepository) Update(ctx context.Context, room *models.Room) error {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, room)
	}
	return nil
}

func (m *mockRoomRepository) Delete(ctx context.Context, id string) error {
	if m.deleteFunc != nil {
		return m.deleteFunc(ctx, id)
	}
	return nil
}

type mockMemberRepository struct {
	getAllByRoomFunc func(ctx context.Context, roomID string) ([]*models.Member, error)
	existsFunc       func(ctx context.Context, roomID, userID string) (bool, error)
	addFunc          func(ctx context.Context, member *models.Member) error
	removeFunc       func(ctx context.Context, member *models.Member) error
}

func (m *mockMemberRepository) GetAllByRoom(ctx context.Context, roomID string) ([]*models.Member, error) {
	if m.getAllByRoomFunc != nil {
		return m.getAllByRoomFunc(ctx, roomID)
	}
	return nil, nil
}

func (m *mockMemberRepository) Exists(ctx context.Context, roomID, userID string) (bool, error) {
	if m.existsFunc != nil {
		return m.existsFunc(ctx, roomID, userID)
	}
	return false, nil
}

func (m *mockMemberRepository) Add(ctx context.Context, member *models.Member) error {
	if m.addFunc != nil {
		return m.addFunc(ctx, member)
	}
	return nil
}

func (m *mockMemberRepository) Remove(ctx context.Context, member *models.Member) error {
	if m.removeFunc != nil {
		return m.removeFunc(ctx, member)
	}
	return nil
}

type mockMessageRepository struct {
	getByRoomFunc func(ctx context.Context, roomID string, offset, limit int) ([]*models.Message, error)
	getByIDFunc   func(ctx context.Context, id string) (*models.Message, error)
	createFunc    func(ctx context.Context, msg *models.Message) error
	updateFunc    func(ctx context.Context, messageID string, content string) error
	deleteFunc    func(ctx context.Context, id, roomID string) error
}

func (m *mockMessageRepository) GetByRoom(ctx context.Context, roomID string, offset, limit int) ([]*models.Message, error) {
	if m.getByRoomFunc != nil {
		return m.getByRoomFunc(ctx, roomID, offset, limit)
	}
	return nil, nil
}

func (m *mockMessageRepository) GetByID(ctx context.Context, id string) (*models.Message, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *mockMessageRepository) Create(ctx context.Context, msg *models.Message) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, msg)
	}
	return nil
}

func (m *mockMessageRepository) Update(ctx context.Context, messageID string, content string) error {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, messageID, content)
	}
	return nil
}

func (m *mockMessageRepository) Delete(ctx context.Context, id, roomID string) error {
	if m.deleteFunc != nil {
		return m.deleteFunc(ctx, id, roomID)
	}
	return nil
}

func TestRoomService_CreateRoom_Validation(t *testing.T) {
	svc := NewRoomService(&mockRoomRepository{})
	_, err := svc.CreateRoom(context.Background(), "")
	if err == nil {
		t.Fatal("expected validation error for empty room name")
	}
}

func TestRoomService_CreateRoom_Success(t *testing.T) {
	var created *models.Room
	roomRepo := &mockRoomRepository{
		createFunc: func(ctx context.Context, room *models.Room) error {
			created = room
			return nil
		},
	}

	svc := NewRoomService(roomRepo)
	room, err := svc.CreateRoom(context.Background(), "general")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if room == nil || room.ID == "" {
		t.Fatal("expected room with generated ID")
	}
	if created == nil || created.Name != "general" {
		t.Fatal("expected repository Create call with room payload")
	}
}

func TestMemberService_AddRoomMember_AlreadyExists(t *testing.T) {
	roomRepo := &mockRoomRepository{
		getByIDFunc: func(ctx context.Context, id string) (*models.Room, error) {
			return &models.Room{ID: id}, nil
		},
	}
	memberRepo := &mockMemberRepository{
		existsFunc: func(ctx context.Context, roomID, userID string) (bool, error) {
			return true, nil
		},
	}
	svc := NewMemberService(memberRepo, roomRepo)

	err := svc.AddRoomMember(context.Background(), "room-1", "user-1")
	if err == nil {
		t.Fatal("expected duplicate member error")
	}
}

func TestMessageService_SendMessage_UserNotMember(t *testing.T) {
	roomRepo := &mockRoomRepository{
		getByIDFunc: func(ctx context.Context, id string) (*models.Room, error) {
			return &models.Room{ID: id}, nil
		},
	}
	memberRepo := &mockMemberRepository{
		existsFunc: func(ctx context.Context, roomID, userID string) (bool, error) {
			return false, nil
		},
	}
	messageRepo := &mockMessageRepository{}

	svc := NewMessageService(messageRepo, roomRepo, memberRepo)
	_, err := svc.SendMessage(context.Background(), "room-1", "user-1", "hello")
	if err == nil {
		t.Fatal("expected membership validation error")
	}
}

func TestMessageService_SendMessage_Success(t *testing.T) {
	roomRepo := &mockRoomRepository{
		getByIDFunc: func(ctx context.Context, id string) (*models.Room, error) {
			return &models.Room{ID: id}, nil
		},
	}
	memberRepo := &mockMemberRepository{
		existsFunc: func(ctx context.Context, roomID, userID string) (bool, error) {
			return true, nil
		},
	}

	var created *models.Message
	messageRepo := &mockMessageRepository{
		createFunc: func(ctx context.Context, msg *models.Message) error {
			created = msg
			return nil
		},
	}

	svc := NewMessageService(messageRepo, roomRepo, memberRepo)
	msg, err := svc.SendMessage(context.Background(), "room-1", "user-1", "hello")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if msg == nil || msg.ID == "" {
		t.Fatal("expected created message with ID")
	}
	if created == nil || created.Content != "hello" {
		t.Fatal("expected repository Create call")
	}
}

func TestMessageService_DeleteMessage_RepositoryError(t *testing.T) {
	expectedErr := errors.New("message not found")
	messageRepo := &mockMessageRepository{
		getByIDFunc: func(ctx context.Context, id string) (*models.Message, error) {
			return nil, expectedErr
		},
	}

	svc := NewMessageService(messageRepo, &mockRoomRepository{}, &mockMemberRepository{})
	err := svc.DeleteMessage(context.Background(), "msg-1")
	if err == nil {
		t.Fatal("expected error when message lookup fails")
	}
}

