package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/pion/webrtc/v4"
)

func ReadLine() string {
    reader := bufio.NewReader(os.Stdin)

    // fmt.Print("Enter Message: ")
    name, _ := reader.ReadString('\n')
    return name
}

func main() {
    ws_client := NewWSClient()
    
    ws_client.Init()

    go ws_client.ReadMessages(func(msg interface{}) {})

    go func() {
        for {
            ws_client.SendMessage(ReadLine())
        }
    }()

    select {}
}

func main2() {
	ws_client := NewWSClient()

	ws_client.Init()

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
		fmt.Println("OnICECandidate", c)

		if c == nil {
			return
		}

		ws_client.SendMessage(map[string]interface{}{
			"type":      "candidate",
			"candidate": c.ToJSON(),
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
	go ws_client.ReadMessages(func(msg interface{}) {
		message := msg.(map[string]interface{})

		switch message["type"] {

		case "offer":
			offer := webrtc.SessionDescription{}
			json.Unmarshal([]byte(message["sdp"].(string)), &offer)

			peerConnection.SetRemoteDescription(offer)

			answer, _ := peerConnection.CreateAnswer(nil)
			peerConnection.SetLocalDescription(answer)

			ws_client.SendMessage(
				map[string]interface{}{
					"type": "answer",
					"sdp":  toJSON(answer)},
			)

		case "answer":
			answer := webrtc.SessionDescription{}
			json.Unmarshal([]byte(message["sdp"].(string)), &answer)

			peerConnection.SetRemoteDescription(answer)

		case "candidate":
			candidate := webrtc.ICECandidateInit{}
			data, _ := json.Marshal(message["candidate"])
			json.Unmarshal(data, &candidate)

			peerConnection.AddICECandidate(candidate)
		}
	})

	// Create offer (first peer)
	offer, _ := peerConnection.CreateOffer(nil)
	peerConnection.SetLocalDescription(offer)

	ws_client.SendMessage(
		map[string]interface{}{
			"type": "offer",
			"sdp":  toJSON(offer)},
	)

	select {}
}

func toJSON(desc webrtc.SessionDescription) string {
	b, _ := json.Marshal(desc)
	return string(b)
}
