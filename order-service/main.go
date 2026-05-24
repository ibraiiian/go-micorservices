package main

import (
	"context"
	"fmt"
	"log"
	"pb" // Merujuk ke folder pb bersama
	"time"

	"github.com/gofiber/fiber/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type User struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func main() {
	// 1. KONEK KE SERVER gRPC USER-SERVICE (PORT 50051)
	// Kita gunakan DialInsecure karena ini dijalankan di jaringan lokal Docker yang aman
	conn, err := grpc.Dial("user-service:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Gagal terhubung ke gRPC Server: %v", err)
	}
	defer conn.Close()

	// 2. Buat objek Client gRPC
	grpcClient := pb.NewUserServiceClient(conn)

	app := fiber.New()

	app.Get("/create-order/:userid", func(c *fiber.Ctx) error {
		userID := c.Params("userid")

		// 3. PANGGIL FUNGSI gRPC (Bukan lewat HTTP Request lagi!)
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		userResponse, err := grpcClient.GetUser(ctx, &pb.UserRequest{Id: userID})
		
		// Jika gRPC server membalas dengan error (User tidak ditemukan)
		if err != nil {
			return c.Status(404).JSON(fiber.Map{
				"error": "Order gagal: User tidak terdaftar di database gRPC!",
			})
		}

		// 4. Bungkus data dari gRPC ke struct lokal untuk dikembalikan ke user
		orderID := fmt.Sprintf("INV-%d-gRPC", time.Now().Unix())
		return c.JSON(fiber.Map{
			"message":  "Order berhasil dibuat lewat gRPC!",
			"order_id": orderID,
			"customer_info": fiber.Map{
				"id":    userResponse.GetId(),
				"name":  userResponse.GetName(),
				"email": userResponse.GetEmail(),
			},
		})
	})

	log.Println("Order Service (gRPC Client) berjalan di port 8002...")
	log.Fatal(app.Listen(":8002"))
}