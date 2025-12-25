package redisclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type PubSub struct {
	client            *redis.Client
	publishRetryCount int
	publishRetryDelay time.Duration
}

func NewPubSub(client *redis.Client) *PubSub {
	return &PubSub{
		client:            client,
		publishRetryCount: 3,
		publishRetryDelay: 150 * time.Millisecond,
	}
}

func RoomMessagesTopic(roomID string) string {
	return fmt.Sprintf("room:%s:messages", roomID)
}

func RoomEventsTopic(roomID string) string {
	return fmt.Sprintf("room:%s:events", roomID)
}

type Event struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

func (ps *PubSub) PublishMessageEvent(ctx context.Context, roomID string, eventType string, payload interface{}) error {
	return ps.publish(ctx, RoomMessagesTopic(roomID), eventType, payload)
}

func (ps *PubSub) PublishRoomEvent(ctx context.Context, roomID string, eventType string, payload interface{}) error {
	return ps.publish(ctx, RoomEventsTopic(roomID), eventType, payload)
}

func (ps *PubSub) publish(ctx context.Context, topic, eventType string, payload interface{}) error {
	ev := Event{
		Type: eventType,
		Data: payload,
	}

	data, err := json.Marshal(ev)
	if err != nil {
		return fmt.Errorf("pubsub marshal: %w", err)
	}

	var lastErr error
	for i := 0; i < ps.publishRetryCount; i++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		err := ps.client.Publish(ctx, topic, data).Err()
		if err == nil {
			return nil
		}

		lastErr = err
		time.Sleep(ps.publishRetryDelay)
	}

	return fmt.Errorf("pubsub publish failed: %w", lastErr)
}

func (ps *PubSub) Subscribe(ctx context.Context, topics ...string) (*redis.PubSub, error) {
	if len(topics) == 0 {
		return nil, errors.New("no topics provided")
	}

	pubsub := ps.client.Subscribe(ctx, topics...)
	_, err := pubsub.Receive(ctx)
	if err != nil {
		_ = pubsub.Close()
		return nil, fmt.Errorf("failed to subscribe: %w", err)
	}

	return pubsub, nil
}

func (ps *PubSub) Channel(pubsub *redis.PubSub) <-chan *redis.Message {
	return pubsub.Channel()
}

func (ps *PubSub) Close(pubsub *redis.PubSub) error {
	return pubsub.Close()
}
