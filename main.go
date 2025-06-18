package main

import (
	"fmt"

	socketio "github.com/doquangtan/gofiber-socket.io"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/proservices/socket-golang-server/web"
	"github.com/proservices/socket-golang-server/chat"
)

func socketIoRoute(app fiber.Router) {
	io := socketio.New()

	io.OnConnection(func(socket *socketio.Socket) {
		fmt.Println("connected:", socket.Id)

		socket.On("disconnect", func(event *socketio.EventPayload) {
			fmt.Println("disconnect:", socket.Id)
		})

		web.RegisterEvents(socket)
		chat.RegisterEvents(socket)
	})

	app.Use("/", io.Middleware)
	app.Route("/socket.io", io.Server)
}
func main() {

	app := fiber.New(fiber.Config{})
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))
	app.Route("/", socketIoRoute)

	app.Listen(":8800")

}
