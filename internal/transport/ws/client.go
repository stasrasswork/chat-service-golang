package ws

import (
	"bytes"
	"context"
	"time"

	"chat_service/pkg/logger"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 512
)

type Client struct {
	hub    *Hub
	conn   *websocket.Conn
	send   chan []byte
	ctx    context.Context
	cancel context.CancelFunc
	RoomID string
	UserID string
}

func NewClient(hub *Hub, conn *websocket.Conn, roomID, userID string) *Client {
	ctx, cancel := context.WithCancel(context.Background())
	return &Client{
		hub:    hub,
		conn:   conn,
		send:   make(chan []byte, 256),
		ctx:    ctx,
		cancel: cancel,
		RoomID: roomID,
		UserID: userID,
	}
}

func (c *Client) ReadPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	lg := logger.GetLoggerFromContext(c.ctx)
	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error { _ = c.conn.SetReadDeadline(time.Now().Add(pongWait)); return nil })

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			lg.Warn(c.ctx, "read message failed", "error", err)
			break
		}
		message = bytes.TrimSpace(message)
		c.hub.broadcast <- &BroadcastMessage{
			RoomID:  c.RoomID,
			Message: message,
		}
	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()
	lg := logger.GetLoggerFromContext(c.ctx)

	for {
		select {
		case message, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				if err := c.conn.WriteMessage(websocket.CloseMessage, []byte{}); err != nil {
					lg.Warn(c.ctx, "failed to send close message", "error", err)
				}
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				lg.Error(c.ctx, "failed to get next writer", "error", err)
				return
			}
			_, _ = w.Write(message)

			n := len(c.send)
			for i := 0; i < n; i++ {
				_, _ = w.Write([]byte{'\n'})
				_, _ = w.Write(<-c.send)
			}
			if err := w.Close(); err != nil {
				lg.Warn(c.ctx, "failed to close writer", "error", err)
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				lg.Warn(c.ctx, "ping failed", "error", err)
				return
			}
		case <-c.ctx.Done():
			lg.Info(c.ctx, "write pump stopped, context done")
			return
		}
	}
}

func (c *Client) Close() {
	c.cancel()
}
