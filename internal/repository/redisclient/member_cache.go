package redisclient

import (
	"context"
	"encoding/json"
	"fmt"

	"chat_service/internal/models"
)

func memberKey(roomID, userID string) string {
	return fmt.Sprintf("room:%s:member:%s", roomID, userID)
}

func roomMembersKey(roomID string) string {
	return fmt.Sprintf("room:%s:members", roomID)
}

func (c *Cache) GetAllMembersByRoom(ctx context.Context, roomID string) ([]*models.Member, error) {
	userIDs, err := c.Client.SMembers(ctx, roomMembersKey(roomID)).Result()
	if err != nil {
		return nil, err
	}

	members := make([]*models.Member, 0, len(userIDs))

	for _, userID := range userIDs {
		val, err := c.Client.Get(ctx, memberKey(roomID, userID)).Result()
		if err != nil {
			continue
		}

		var member models.Member
		if err := json.Unmarshal([]byte(val), &member); err != nil {
			continue
		}

		members = append(members, &member)
	}

	return members, nil
}

func (c *Cache) AddMember(ctx context.Context, member *models.Member) error {
	data, err := json.Marshal(member)
	if err != nil {
		return err
	}

	pipe := c.Client.TxPipeline()

	pipe.Set(ctx, memberKey(member.RoomID, member.UserID), data, c.TTL)
	pipe.SAdd(ctx, roomMembersKey(member.RoomID), member.UserID)

	_, err = pipe.Exec(ctx)
	return err
}

func (c *Cache) RemoveMember(ctx context.Context, member *models.Member) error {
	pipe := c.Client.TxPipeline()

	pipe.Del(ctx, memberKey(member.RoomID, member.UserID))
	pipe.SRem(ctx, roomMembersKey(member.RoomID), member.UserID)

	_, err := pipe.Exec(ctx)
	return err
}
