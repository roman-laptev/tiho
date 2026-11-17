package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait = 10 * time.Second
	pongWait  = 60 * time.Second
	authWait  = 10 * time.Second
)

type WsClient struct {
	url   string
	token string

	mu        sync.Mutex
	writeMu   sync.Mutex
	conn      *websocket.Conn
	clientID  string
	connected bool
	closed    bool

	onMsg          func(map[string]any)
	onConnected    func()
	onDisconnectFn func()
}

func NewWsClient(url, token string) *WsClient {
	return &WsClient{url: url, token: token}
}

func (c *WsClient) SetOnMsg(fn func(map[string]any)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onMsg = fn
}

func (c *WsClient) SetOnConnected(fn func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onConnected = fn
}

func (c *WsClient) SetOnDisconnected(fn func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onDisconnectFn = fn
}

func (c *WsClient) ClientID() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.clientID
}

func (c *WsClient) IsConnected() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.connected && !c.closed
}

func (c *WsClient) Connect() error {
	conn, _, err := websocket.DefaultDialer.Dial(c.url, nil)
	if err != nil {
		return fmt.Errorf("dial: %w", err)
	}

	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		_ = conn.Close()
		return errors.New("client closed")
	}
	c.conn = conn
	c.mu.Unlock()

	if err := c.writeJSON(map[string]any{
		"type":          "auth",
		"proto_version": 1,
		"token":         c.token,
	}); err != nil {
		_ = conn.Close()
		return fmt.Errorf("send auth: %w", err)
	}

	_ = conn.SetReadDeadline(time.Now().Add(authWait))
	_, data, err := conn.ReadMessage()
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("read auth_ok: %w", err)
	}

	var env struct {
		Type     string `json:"type"`
		ClientID string `json:"client_id"`
		Reason   string `json:"reason"`
	}
	if err := json.Unmarshal(data, &env); err != nil {
		_ = conn.Close()
		return fmt.Errorf("parse auth_ok: %w", err)
	}
	if env.Type == "auth_err" {
		_ = conn.Close()
		return fmt.Errorf("auth rejected: %s", env.Reason)
	}
	if env.Type != "auth_ok" {
		_ = conn.Close()
		return fmt.Errorf("expected auth_ok, got %q", env.Type)
	}

	c.mu.Lock()
	c.clientID = env.ClientID
	c.connected = true
	onConn := c.onConnected
	c.mu.Unlock()

	log.Printf("connected as %s", env.ClientID)

	_ = conn.SetReadDeadline(time.Now().Add(pongWait))
	go c.readLoop(conn)

	if onConn != nil {
		onConn()
	}
	return nil
}

func (c *WsClient) readLoop(conn *websocket.Conn) {
	defer c.onDisconnected()

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		_ = conn.SetReadDeadline(time.Now().Add(pongWait))

		var frame map[string]any
		if err := json.Unmarshal(data, &frame); err != nil {
			continue
		}
		t, _ := frame["type"].(string)
		switch t {
		case "ping":
			_ = c.writeJSON(map[string]any{
				"type": "pong",
				"ts":   time.Now().UnixMilli(),
			})
		case "pong":
		case "msg":
			c.mu.Lock()
			fn := c.onMsg
			c.mu.Unlock()
			if fn != nil {
				go fn(frame)
			}
		}
	}
}

func (c *WsClient) onDisconnected() {
	c.mu.Lock()
	c.connected = false
	fn := c.onDisconnectFn
	c.mu.Unlock()
	log.Printf("disconnected")
	if fn != nil {
		fn()
	}
}

func (c *WsClient) writeJSON(v any) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	c.mu.Lock()
	conn := c.conn
	closed := c.closed
	c.mu.Unlock()
	if conn == nil || closed {
		return errors.New("not connected")
	}

	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
	return conn.WriteMessage(websocket.TextMessage, b)
}

func (c *WsClient) SendMsg(chatID, clientMsgID, payload string) error {
	return c.writeJSON(map[string]any{
		"type":          "msg",
		"chat_id":       chatID,
		"client_msg_id": clientMsgID,
		"enc":           "none",
		"payload":       payload,
		"client_ts":     time.Now().UnixMilli(),
	})
}

func (c *WsClient) SendAck(chatID string, seq int64) error {
	return c.writeJSON(map[string]any{
		"type":    "ack",
		"chat_id": chatID,
		"seq":     seq,
	})
}

func (c *WsClient) SendRead(chatID string, upTo int64) error {
	return c.writeJSON(map[string]any{
		"type":    "read",
		"chat_id": chatID,
		"up_to":   upTo,
		"read_ts": time.Now().UnixMilli(),
	})
}

func (c *WsClient) Close() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	conn := c.conn
	c.mu.Unlock()
	if conn != nil {
		_ = conn.Close()
	}
}
