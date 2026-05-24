package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/proxy"
)

func main() {
	app := fiber.New(fiber.Config{
		ReadBufferSize: 64 * 1024,
	})

	// Jika frontend memanggil /api/users/1, Gateway akan meneruskannya ke user-service
	app.Get("/api/users/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		targetURL := "http://user-service:8001/users/" + id

		// Meneruskan request persis seperti aslinya
		return proxy.Do(c, targetURL)
	})

	// Jika frontend memanggil /api/orders/1, Gateway meneruskannya ke order-service
	app.Get("/api/orders/:userid", func(c *fiber.Ctx) error {
		userID := c.Params("userid")
		targetURL := "http://order-service:8002/create-order/" + userID

		return proxy.Do(c, targetURL)
	})

	log.Println("API Gateway berjalan di port 8000...")
	log.Fatal(app.Listen(":8000"))
}
