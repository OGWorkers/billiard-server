package ws

import (
	"encoding/json"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
	sendQueueSize  = 64
)

// Client — одно активное WS-подключение.
// На пользователя может быть несколько Client'ов (несколько вкладок/устройств).
// Клиент сам решает, какие комнаты ему интересны, через subscribe/unsubscribe.
type Client struct {
	hub    *Hub
	conn   *websocket.Conn
	userID int64
	send   chan Event
}

// Serve — точка входа для WS-handler'а: создаёт клиента и держит соединение до закрытия.
func Serve(hub *Hub, conn *websocket.Conn, userID int64) {
	c := &Client{
		hub:    hub,
		conn:   conn,
		userID: userID,
		send:   make(chan Event, sendQueueSize),
	}
	c.serve()
}

func (c *Client) serve() {
	done := make(chan struct{})
	go c.writePump(done)
	c.readPump()

	close(done)
	c.hub.dropClient(c)
	_ = c.conn.Close()
}

func (c *Client) readPump() {
	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}

		var cmd ClientCommand
		if err := json.Unmarshal(data, &cmd); err != nil {
			continue
		}

		c.applyCommand(cmd)
	}
}

func (c *Client) writePump(done <-chan struct{}) {
	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()

	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteJSON(msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case <-done:
			return
		}
	}
}

func (c *Client) applyCommand(cmd ClientCommand) {
	if len(cmd.Rooms) == 0 {
		return
	}

	switch cmd.Action {
	case ActionSubscribe:
		for _, room := range cmd.Rooms {
			c.hub.join(c, room)
		}
	case ActionUnsubscribe:
		for _, room := range cmd.Rooms {
			c.hub.leave(c, room)
		}
	}
}

// enqueue — неблокирующая постановка в очередь.
// Если буфер забит (медленный клиент) — событие дропается, чтобы не тормозить hub.
func (c *Client) enqueue(msg Event) {
	select {
	case c.send <- msg:
	default:
	}
}
