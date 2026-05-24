package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// Kita buat struct yang sama untuk menampung balasan dari user-service
type User struct {
	ID    UserID `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type UserID uint

func (id *UserID) UnmarshalJSON(data []byte) error {
	var raw string
	if len(data) > 0 && data[0] == '"' {
		if err := json.Unmarshal(data, &raw); err != nil {
			return err
		}
	} else {
		raw = string(data)
	}

	value, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return err
	}

	*id = UserID(value)
	return nil
}

func main() {
	app := fiber.New(fiber.Config{
		ReadBufferSize: 64 * 1024,
	})

	// Kita pakai GET dulu agar gampang di-test langsung lewat browser
	app.Get("/create-order/:userid", func(c *fiber.Ctx) error {
		userID := c.Params("userid")

		// 1. Tembak User Service untuk minta data user
		userServiceURL := fmt.Sprintf("http://user-service:8001/users/%s", userID)
		resp, err := http.Get(userServiceURL)

		// Jika service mati atau network error
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Gagal menghubungi User Service"})
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Gagal membaca response User Service"})
		}

		// 2. Cek apakah user ditemukan (Jika user-service membalas error 404)
		if resp.StatusCode != http.StatusOK {
			return c.Status(400).JSON(fiber.Map{"error": "Order gagal: User tidak terdaftar!"})
		}

		// 3. Terjemahkan balasan JSON dari User Service ke dalam struct Go
		var user User
		if err := json.Unmarshal(body, &user); err != nil {
			log.Printf("Gagal decode response User Service: %v, body: %s", err, string(body))
			return c.Status(500).JSON(fiber.Map{
				"error": "Gagal membaca data user",
				"body":  string(body),
			})
		}

		// 4. Jika semua aman, kembalikan status sukses beserta data user-nya
		return c.JSON(fiber.Map{
			"message":       "Order berhasil dibuat!",
			"order_id":      "INV-2026-999",
			"customer_info": user, // <- Data ini hasil ngambil dari user-service!
		})
	})

	// Jalankan order-service di port 8002
	log.Println("Order Service berjalan di port 8002...")
	log.Fatal(app.Listen(":8002"))
}

replace pb => ../pb