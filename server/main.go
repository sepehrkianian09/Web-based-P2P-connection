package main

import (
    "log"
    "net/http"
    "sync"

    "github.com/gorilla/websocket"
)

type Client struct {
    conn *websocket.Conn
}

var (
    upgrader = websocket.Upgrader{
        CheckOrigin: func(r *http.Request) bool { return true },
    }

    rooms   = make(map[string][]*Client)
    roomsMu sync.Mutex
)

type WSMessage struct {
    Type    string      `json:"type"`
    Group   string      `json:"group"`
    Message interface{} `json:"message,omitempty"`
}

func handleWS(w http.ResponseWriter, r *http.Request) {
    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        return
    }

    client := &Client{conn: conn}

    for {
        var msg WSMessage
        if err := conn.ReadJSON(&msg); err != nil {
            break
        }

        msgType := msg.Type

        switch msgType {

        case "create group":
            groupName := msg.Group

            roomsMu.Lock()
            if _, exists := rooms[groupName]; !exists {
                rooms[groupName] = []*Client{}
            }
            roomsMu.Unlock()

        case "join group":
            groupName := msg.Group

            roomsMu.Lock()
            if clients, exists := rooms[groupName]; exists {
                rooms[groupName] = append(clients, client)
            }
            roomsMu.Unlock()

        case "message group":
            groupName := msg.Group

            roomsMu.Lock()
            peers := rooms[groupName]
            roomsMu.Unlock()

            // forward to other peers
            for _, p := range peers {
                if p != client {
                    p.conn.WriteJSON(msg.Message)
                }
            }
        }
    }
}

func main() {
    http.HandleFunc("/ws", handleWS)

    log.Println("Signaling server running on :8080")
    http.ListenAndServe(":8080", nil)
}