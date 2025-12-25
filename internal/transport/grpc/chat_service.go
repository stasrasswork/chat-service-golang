package grpc

import (
	"context"
	"io"
	"time"

	"chat_service/internal/models"
	"chat_service/internal/repository/redisclient"
	"chat_service/internal/service"
	chatpb "chat_service/pkg/api/chatpb/api"
	"chat_service/pkg/logger"

	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ChatGRPCServer struct {
	chatpb.UnimplementedChatServiceServer
	roomService    *service.RoomService
	memberService  *service.MemberService
	messageService *service.MessageService
	pubsub         *redisclient.PubSub
}

func NewChatGRPCServer(
	roomSvc *service.RoomService,
	memberSvc *service.MemberService,
	messageSvc *service.MessageService,
	pub *redisclient.PubSub,
) *ChatGRPCServer {
	return &ChatGRPCServer{
		roomService:    roomSvc,
		memberService:  memberSvc,
		messageService: messageSvc,
		pubsub:         pub,
	}
}

func (s *ChatGRPCServer) GetRooms(ctx context.Context, req *chatpb.GetRoomsRequest) (*chatpb.GetRoomsResponse, error) {
	rooms, err := s.roomService.GetAllRooms(ctx)
	if err != nil {
		return nil, err
	}

	resp := &chatpb.GetRoomsResponse{
		Rooms: make([]*chatpb.ChatRoom, 0, len(rooms)),
	}
	for _, r := range rooms {
		members, err := s.memberService.GetRoomMembers(ctx, r.ID)
		if err != nil {
			logger.GetLoggerFromContext(ctx).Warn(ctx, "failed to load members for room", "room_id", r.ID, "error", err)
			members = []*models.Member{}
		}

		pbMembers := make([]*chatpb.User, 0, len(members))
		for _, m := range members {
			pbMembers = append(pbMembers, &chatpb.User{
				Id:       m.UserID,
				Username: "",
			})
		}

		resp.Rooms = append(resp.Rooms, &chatpb.ChatRoom{
			Id:        r.ID,
			Name:      r.Name,
			Members:   pbMembers,
			CreatedAt: timestamppb.New(r.CreatedAt),
		})
	}

	return resp, nil
}

func (s *ChatGRPCServer) CreateRoom(ctx context.Context, req *chatpb.CreateRoomRequest) (*chatpb.CreateRoomResponse, error) {
	room, err := s.roomService.CreateRoom(ctx, req.Name)
	if err != nil {
		return nil, err
	}

	return &chatpb.CreateRoomResponse{
		Room: &chatpb.ChatRoom{
			Id:        room.ID,
			Name:      room.Name,
			Members:   []*chatpb.User{},
			CreatedAt: timestamppb.New(room.CreatedAt),
		},
	}, nil
}

func (s *ChatGRPCServer) GetRoom(ctx context.Context, req *chatpb.GetRoomRequest) (*chatpb.GetRoomResponse, error) {
	room, err := s.roomService.GetRoomByID(ctx, req.RoomId)
	if err != nil {
		return nil, err
	}

	members, err := s.memberService.GetRoomMembers(ctx, req.RoomId)
	if err != nil {
		logger.GetLoggerFromContext(ctx).Warn(ctx, "failed to load members for room", "room_id", req.RoomId, "error", err)
		members = []*models.Member{}
	}

	pbMembers := make([]*chatpb.User, 0, len(members))
	for _, m := range members {
		pbMembers = append(pbMembers, &chatpb.User{
			Id:       m.UserID,
			Username: "",
		})
	}

	return &chatpb.GetRoomResponse{
		Room: &chatpb.ChatRoom{
			Id:        room.ID,
			Name:      room.Name,
			Members:   pbMembers,
			CreatedAt: timestamppb.New(room.CreatedAt),
		},
	}, nil
}

func (s *ChatGRPCServer) GetRoomMembers(ctx context.Context, req *chatpb.GetRoomMembersRequest) (*chatpb.GetRoomMembersResponse, error) {
	members, err := s.memberService.GetRoomMembers(ctx, req.RoomId)
	if err != nil {
		return nil, err
	}

	resp := &chatpb.GetRoomMembersResponse{
		Members: make([]*chatpb.User, 0, len(members)),
	}
	for _, m := range members {
		resp.Members = append(resp.Members, &chatpb.User{
			Id:       m.UserID,
			Username: "",
		})
	}

	return resp, nil
}

func (s *ChatGRPCServer) AddRoomMember(ctx context.Context, req *chatpb.AddRoomMemberRequest) (*chatpb.AddRoomMemberResponse, error) {
	if err := s.memberService.AddRoomMember(ctx, req.RoomId, req.UserId); err != nil {
		return nil, err
	}

	room, err := s.roomService.GetRoomByID(ctx, req.RoomId)
	if err != nil {
		return nil, err
	}

	members, err := s.memberService.GetRoomMembers(ctx, req.RoomId)
	if err != nil {
		logger.GetLoggerFromContext(ctx).Warn(ctx, "failed to load members for room", "room_id", req.RoomId, "error", err)
		members = []*models.Member{}
	}

	pbMembers := make([]*chatpb.User, 0, len(members))
	for _, m := range members {
		pbMembers = append(pbMembers, &chatpb.User{
			Id:       m.UserID,
			Username: "",
		})
	}

	return &chatpb.AddRoomMemberResponse{
		Room: &chatpb.ChatRoom{
			Id:        room.ID,
			Name:      room.Name,
			Members:   pbMembers,
			CreatedAt: timestamppb.New(room.CreatedAt),
		},
	}, nil
}

func (s *ChatGRPCServer) RemoveRoomMember(ctx context.Context, req *chatpb.RemoveRoomMemberRequest) (*chatpb.RemoveRoomMemberResponse, error) {
	if err := s.memberService.RemoveRoomMember(ctx, req.RoomId, req.UserId); err != nil {
		return nil, err
	}

	room, err := s.roomService.GetRoomByID(ctx, req.RoomId)
	if err != nil {
		return nil, err
	}

	members, err := s.memberService.GetRoomMembers(ctx, req.RoomId)
	if err != nil {
		logger.GetLoggerFromContext(ctx).Warn(ctx, "failed to load members for room", "room_id", req.RoomId, "error", err)
		members = []*models.Member{}
	}

	pbMembers := make([]*chatpb.User, 0, len(members))
	for _, m := range members {
		pbMembers = append(pbMembers, &chatpb.User{
			Id:       m.UserID,
			Username: "",
		})
	}

	return &chatpb.RemoveRoomMemberResponse{
		Room: &chatpb.ChatRoom{
			Id:        room.ID,
			Name:      room.Name,
			Members:   pbMembers,
			CreatedAt: timestamppb.New(room.CreatedAt),
		},
	}, nil
}

func (s *ChatGRPCServer) GetMessages(ctx context.Context, req *chatpb.GetMessagesRequest) (*chatpb.GetMessagesResponse, error) {
	limit := int(req.Limit)
	offset := int(req.Offset)

	msgs, err := s.messageService.GetMessages(ctx, req.RoomId, offset, limit)
	if err != nil {
		return nil, err
	}

	resp := &chatpb.GetMessagesResponse{
		Messages: make([]*chatpb.Message, 0, len(msgs)),
	}
	for _, m := range msgs {
		resp.Messages = append(resp.Messages, &chatpb.Message{
			Id:        m.ID,
			RoomId:    m.RoomID,
			SenderId:  m.SenderID,
			Content:   m.Content,
			CreatedAt: timestamppb.New(m.CreatedAt),
		})
	}

	return resp, nil
}

func (s *ChatGRPCServer) SendMessage(ctx context.Context, req *chatpb.SendMessageRequest) (*chatpb.SendMessageResponse, error) {
	msg, err := s.messageService.SendMessage(ctx, req.RoomId, req.SenderId, req.Content)
	if err != nil {
		return nil, err
	}

	if s.pubsub != nil {
		_ = s.pubsub.PublishMessageEvent(ctx, req.RoomId, "created", msg)
	}

	return &chatpb.SendMessageResponse{
		Message: &chatpb.Message{
			Id:        msg.ID,
			RoomId:    msg.RoomID,
			SenderId:  msg.SenderID,
			Content:   msg.Content,
			CreatedAt: timestamppb.New(msg.CreatedAt),
		},
	}, nil
}

func (s *ChatGRPCServer) UpdateMessage(ctx context.Context, req *chatpb.UpdateMessageRequest) (*chatpb.UpdateMessageResponse, error) {
	msg, err := s.messageService.UpdateMessage(ctx, req.MessageId, req.Content)
	if err != nil {
		return nil, err
	}

	return &chatpb.UpdateMessageResponse{
		Message: &chatpb.Message{
			Id:        msg.ID,
			RoomId:    msg.RoomID,
			SenderId:  msg.SenderID,
			Content:   msg.Content,
			CreatedAt: timestamppb.New(msg.CreatedAt),
		},
	}, nil
}

func (s *ChatGRPCServer) DeleteMessage(ctx context.Context, req *chatpb.DeleteMessageRequest) (*chatpb.DeleteMessageResponse, error) {
	if err := s.messageService.DeleteMessage(ctx, req.MessageId); err != nil {
		return nil, err
	}

	return &chatpb.DeleteMessageResponse{Success: true}, nil
}

func (s *ChatGRPCServer) Connect(stream chatpb.ChatService_ConnectServer) error {
	lg := logger.GetLoggerFromContext(stream.Context())
	lg.Info(stream.Context(), "stream connection established")

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			lg.Info(stream.Context(), "stream connection closed by client")
			return nil
		}
		if err != nil {
			lg.Error(stream.Context(), "stream receive error", "error", err)
			return err
		}

		switch event := req.Event.(type) {
		case *chatpb.ChatStreamRequest_SendMessage:
			payload := event.SendMessage
			msg, err := s.messageService.SendMessage(stream.Context(), payload.RoomId, payload.SenderId, payload.Content)
			if err != nil {
				lg.Error(stream.Context(), "failed to send message", "error", err)
				return err
			}

			if s.pubsub != nil {
				if err := s.pubsub.PublishMessageEvent(stream.Context(), payload.RoomId, "created", msg); err != nil {
					lg.Warn(stream.Context(), "failed to publish message event", "error", err)
				}
			}

			if err := stream.Send(&chatpb.ChatStreamResponse{
				Timestamp: timestamppb.New(time.Now()),
				Event: &chatpb.ChatStreamResponse_NewMessage{
					NewMessage: &chatpb.Message{
						Id:        msg.ID,
						RoomId:    msg.RoomID,
						SenderId:  msg.SenderID,
						Content:   msg.Content,
						CreatedAt: timestamppb.New(msg.CreatedAt),
					},
				},
			}); err != nil {
				lg.Error(stream.Context(), "failed to send response", "error", err)
				return err
			}
		case *chatpb.ChatStreamRequest_Typing:
			typingUserID := getUserIDFromMetadata(stream.Context())
			if typingUserID == "" {
				lg.Warn(stream.Context(), "typing event without user-id in metadata")
			}

			if err := stream.Send(&chatpb.ChatStreamResponse{
				Timestamp: timestamppb.New(time.Now()),
				Event: &chatpb.ChatStreamResponse_Typing{
					Typing: &chatpb.TypingNotification{
						RoomId: event.Typing.RoomId,
						UserId: typingUserID,
					},
				},
			}); err != nil {
				lg.Error(stream.Context(), "failed to send typing notification", "error", err)
				return err
			}
		default:
			continue
		}
	}
}

func getUserIDFromMetadata(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}
	userIDs := md.Get("user-id")
	if len(userIDs) > 0 {
		return userIDs[0]
	}
	return ""
}
