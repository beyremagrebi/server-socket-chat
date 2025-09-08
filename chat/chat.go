package chat

import (
	"encoding/json"
	"fmt"

	socketio "github.com/doquangtan/gofiber-socket.io"
	"github.com/proservices/socket-golang-server/types"
)

func RegisterEvents(server *socketio.Socket) {
	server.On("join-chat-room", func(event *socketio.EventPayload) {
		rawData, err := json.Marshal(event.Data[0])
		if err != nil {
			fmt.Println("Error marshalling data:", err)
			return
		}

		var payload types.JoinChatRoomPayload
		if err := json.Unmarshal(rawData, &payload); err != nil {
			fmt.Println("Error unmarshalling data:", err)
			return
		}

		for _, chatId := range payload.ChatIds {
			server.Join(chatId)
		}
	})

	server.On("typing-in-room", func(event *socketio.EventPayload) {

		rawData, err := json.Marshal(event.Data[0])
		if err != nil {
			fmt.Println("Error marshalling data:", err)
			return
		}
		var payload types.TypingPayload
		if err := json.Unmarshal(rawData, &payload); err != nil {
			fmt.Println("Error unmarshalling data:", err)
			return
		}

		server.To(payload.Room).Emit("user-typing", payload)
	})

	server.On("stop-typing-in-room", func(event *socketio.EventPayload) {

		rawData, err := json.Marshal(event.Data[0])
		if err != nil {
			fmt.Println("Error marshalling data:", err)
			return
		}
		var payload types.TypingPayload
		if err := json.Unmarshal(rawData, &payload); err != nil {
			fmt.Println("Error unmarshalling data:", err)
			return
		}

		server.To(payload.Room).Emit("stop-typing", payload)
	})

	server.On("new-message", func(event *socketio.EventPayload) {
		rawData, err := json.Marshal(event.Data[0])
		if err != nil {
			fmt.Println("Error marshalling data:", err)
			return
		}
		var payload types.MessagePayload
		if err := json.Unmarshal(rawData, &payload); err != nil {
			fmt.Println("Error unmarshalling data:", err)
			return
		}

		server.To(payload.Room).Emit("message-received", payload)
	})

}
