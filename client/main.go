package main

import (
    "encoding/json"
    "log"
    "net/url"

    "github.com/gorilla/websocket"
    "github.com/pion/webrtc/v4"
)

type WSMessage struct {
    Type    string      `json:"type"`
    Group   string      `json:"group"`
    Message interface{} `json:"message,omitempty"`
}

func main() {
    // Connect to signaling server
    u := url.URL{Scheme: "ws", Host: "localhost:8080", Path: "/ws"}
    ws, _, _ := websocket.DefaultDialer.Dial(u.String(), nil)

    // Join room
    ws.WriteJSON(WSMessage{
        Type:  "join group",
        Group: "test",
    })

    // WebRTC config
    config := webrtc.Configuration{
        ICEServers: []webrtc.ICEServer{
            {
                URLs: []string{"stun:stun.l.google.com:19302"},
            },
        },
    }

    peerConnection, _ := webrtc.NewPeerConnection(config)

    // Handle ICE candidates
    peerConnection.OnICECandidate(func(c *webrtc.ICECandidate) {
        if c == nil {
            return
        }

        ws.WriteJSON(WSMessage{
            Type:    "candidate",
            Group:   "test",
            Message: c.ToJSON(),
        })
    })

    // Create data channel (only one side should do this in real apps)
    dc, _ := peerConnection.CreateDataChannel("data", nil)

    dc.OnOpen(func() {
        log.Println("Connected!")
        dc.SendText("hello from Go")
    })

    dc.OnMessage(func(msg webrtc.DataChannelMessage) {
        log.Println("Received:", string(msg.Data))
    })

    // Receive messages from signaling server
    go func() {
        for {
            var msg map[string]interface{}
            ws.ReadJSON(&msg)

            switch msg["type"] {

            case "offer":
                offer := webrtc.SessionDescription{}
                json.Unmarshal([]byte(msg["sdp"].(string)), &offer)

                peerConnection.SetRemoteDescription(offer)

                answer, _ := peerConnection.CreateAnswer(nil)
                peerConnection.SetLocalDescription(answer)

                ws.WriteJSON(map[string]interface{}{
                    "type": "answer",
                    "sdp":  toJSON(answer),
                })

            case "answer":
                answer := webrtc.SessionDescription{}
                json.Unmarshal([]byte(msg["sdp"].(string)), &answer)

                peerConnection.SetRemoteDescription(answer)

            case "candidate":
                candidate := webrtc.ICECandidateInit{}
                data, _ := json.Marshal(msg["candidate"])
                json.Unmarshal(data, &candidate)

                peerConnection.AddICECandidate(candidate)
            }
        }
    }()

    // Create offer (first peer)
    offer, _ := peerConnection.CreateOffer(nil)
    peerConnection.SetLocalDescription(offer)

    ws.WriteJSON(map[string]interface{}{
        "type": "offer",
        "sdp":  toJSON(offer),
    })

    select {}
}

func toJSON(desc webrtc.SessionDescription) string {
    b, _ := json.Marshal(desc)
    return string(b)
}