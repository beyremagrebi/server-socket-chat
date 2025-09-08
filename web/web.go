package web

import (
	"fmt"

	socketio "github.com/doquangtan/gofiber-socket.io"
)

func RegisterEvents(server *socketio.Socket) {
	// server.OnEvent("/", "join", func(s socketio.Conn, room string) {
	// 	fmt.Printf("User joined to room %s\n", room)
	// 	s.Join(room)
	// })
	server.On("join", func(event *socketio.EventPayload) {
		fmt.Println("user joined room :", event.Data[0])
		room, ok := event.Data[0].(string)
		if !ok {
			fmt.Println("First argument is not a string!")
			return
		}
		server.Join(room)
		server.To(room).Emit("message", "Hello from room "+room)
	});

	server.On("send-meet-notification", func(event *socketio.EventPayload) {

		server.To("studiffy").Emit("send-meet-notification", event.Data[0])

	})

	server.On("accesDeniedForRule", func(event *socketio.EventPayload) {

		server.To("studiffy").Emit("accesDeniedForRule", event.Data[0])

	})
}
