package redisclient

import (
	"context"
	"encoding/json"
	"fmt"

	"chat_service/internal/models"
)

func roomKey(roomID string) string {
	return fmt.Sprintf("room:%s", roomID)
}

func roomsKey() string {
	return "rooms:all"
}

func (c *Cache) GetAllRooms(ctx context.Context) ([]*models.Room, error) {
	ids, err := c.Client.SMembers(ctx, roomsKey()).Result()
	if err != nil {
		return nil, err
	}

	rooms := make([]*models.Room, 0, len(ids))

	for _, id := range ids {
		val, err := c.Client.Get(ctx, roomKey(id)).Result()
		if err != nil {
			continue
		}

		var room models.Room
		if err := json.Unmarshal([]byte(val), &room); err != nil {
			continue
		}

		rooms = append(rooms, &room)
	}

	return rooms, nil
}

func (c *Cache) GetRoomByID(ctx context.Context, id string) (*models.Room, error) {
	val, err := c.Client.Get(ctx, roomKey(id)).Result()
	if err != nil {
		return nil, err
	}

	var room models.Room
	if err := json.Unmarshal([]byte(val), &room); err != nil {
		return nil, err
	}

	return &room, nil
}

func (c *Cache) CreateRoom(ctx context.Context, room *models.Room) error {
	data, err := json.Marshal(room)
	if err != nil {
		return err
	}

	pipe := c.Client.TxPipeline()

	pipe.Set(ctx, roomKey(room.ID), data, c.TTL)
	pipe.SAdd(ctx, roomsKey(), room.ID)

	_, err = pipe.Exec(ctx)
	return err
}

func (c *Cache) UpdateRoom(ctx context.Context, room *models.Room) error {
	data, err := json.Marshal(room)
	if err != nil {
		return err
	}

	return c.Client.Set(ctx, roomKey(room.ID), data, c.TTL).Err()
}

func (c *Cache) DeleteRoom(ctx context.Context, id string) error {
	pipe := c.Client.TxPipeline()

	pipe.Del(ctx, roomKey(id))
	pipe.SRem(ctx, roomsKey(), id)

	_, err := pipe.Exec(ctx)
	return err
}
