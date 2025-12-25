package redisclient

import (
	"chat_service/internal/models"
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"
)

func messageKey(messageID string) string {
	return fmt.Sprintf("message:%s", messageID)
}

func roomMessagesKey(roomID string) string {
	return fmt.Sprintf("room:%s:messages", roomID)
}

func (c *Cache) GetMessagesByRoom(ctx context.Context, roomID string, offset, limit int) ([]*models.Message, error) {

	start := int64(offset)
	stop := int64(offset + limit - 1)

	ids, err := c.Client.ZRevRange(ctx, roomMessagesKey(roomID), start, stop).Result()
	if err != nil {
		return nil, err
	}

	messages := make([]*models.Message, 0, len(ids))

	for _, id := range ids {
		val, err := c.Client.Get(ctx, messageKey(id)).Result()
		if err != nil {
			continue
		}

		var msg models.Message
		if err := json.Unmarshal([]byte(val), &msg); err != nil {
			continue
		}

		messages = append(messages, &msg)
	}

	return messages, nil
}

func (c *Cache) GetMessageByID(ctx context.Context, id string) (*models.Message, error) {
	val, err := c.Client.Get(ctx, messageKey(id)).Result()
	if err != nil {
		return nil, err
	}

	var msg models.Message
	if err := json.Unmarshal([]byte(val), &msg); err != nil {
		return nil, err
	}

	return &msg, nil
}

func (c *Cache) CreateMessage(ctx context.Context, msg *models.Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	score := float64(msg.CreatedAt.Unix())

	pipe := c.Client.TxPipeline()

	pipe.Set(ctx, messageKey(msg.ID), data, c.TTL)
	pipe.ZAdd(ctx, roomMessagesKey(msg.RoomID), redisZ(score, msg.ID))

	_, err = pipe.Exec(ctx)
	return err
}

func (c *Cache) UpdateMessage(ctx context.Context, messageID string, content string) error {
	val, err := c.Client.Get(ctx, messageKey(messageID)).Result()
	if err != nil {
		return err
	}

	var msg models.Message
	if err := json.Unmarshal([]byte(val), &msg); err != nil {
		return err
	}

	msg.Content = content

	data, err := json.Marshal(&msg)
	if err != nil {
		return err
	}

	return c.Client.Set(ctx, messageKey(messageID), data, c.TTL).Err()
}

func (c *Cache) DeleteMessage(ctx context.Context, id string, roomID string) error {
	pipe := c.Client.TxPipeline()

	pipe.Del(ctx, messageKey(id))
	pipe.ZRem(ctx, roomMessagesKey(roomID), id)

	_, err := pipe.Exec(ctx)
	return err
}

func redisZ(score float64, member string) redis.Z {
	return redis.Z{
		Score:  score,
		Member: member,
	}
}
