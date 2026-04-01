package main

import (
	"fmt"
	"net/url"

	"github.com/gorilla/websocket"
)

type WSMessage struct {
    Type    string      `json:"type"`
    Group   string      `json:"group"`
    Message interface{} `json:"message,omitempty"`
}

type WS_Client struct {
	ws *websocket.Conn
	readingMessages bool
}

func NewWSClient() *WS_Client {
	// Connect to signaling server
    u := url.URL{Scheme: "ws", Host: "localhost:8080", Path: "/ws"}
    ws, _, _ := websocket.DefaultDialer.Dial(u.String(), nil)

	return &WS_Client{
		ws: ws,
	}
}

func (c *WS_Client) Init() {
	c.joinGroup("test")
}

func (c *WS_Client) joinGroup(groupName string) {
	c.ws.WriteJSON(WSMessage{
		Type:  "join group",
		Group: groupName,
	})
}

func (c *WS_Client) SendMessage(msg interface{}) {
    fmt.Println("Sending message:", msg)
	c.ws.WriteJSON(WSMessage{
		Type:    "message group",
		Group:   "test",
		Message: msg,
	})
}

func (c *WS_Client) ReadMessages(handler func(interface{})) {
	if c.readingMessages {
		fmt.Println("Already reading messages")
		return
	}
	c.readingMessages = true
	for {
		var msg WSMessage
		c.ws.ReadJSON(&msg)
		switch msg.Type {
		case "message group":
            fmt.Println("Received message:", msg.Message)
			handler(msg.Message)
		default:
			fmt.Println("Received invalid message with type:", msg.Type)
		}
	}
}