package main

import (
	"context"
	"log"
	"net"
	"pb" // Ini merujuk ke folder pb kita tadi

	"github.com/gofiber/fiber/v2"
	"google.golang.org/grpc"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type User struct {
	ID    uint   `json:"id" gorm:"primaryKey"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// 1. Buat struct Server gRPC yang mengimplementasikan UserService di file proto
type grpcServer struct {
	pb.UnimplementedUserServiceServer
	db *gorm.DB
}

// 2. Fungsi GetUser yang akan dipanggil oleh order-service lewat gRPC
func (s *grpcServer) GetUser(ctx context.Context, req *pb.UserRequest) (*pb.UserResponse, error) {
	var user User
	result := s.db.First(&user, req.GetId())
	if result.Error != nil {
		return nil, result.Error
	}

	// Kembalikan data dalam bentuk format gRPC Response
	return &pb.UserResponse{
		Id:    uint32(user.ID),
		Name:  user.Name,
		Email: user.Email,
	}, nil
}

func main() {
	// Koneksi Database
	dsn := "host=db user=root password=secretpassword dbname=ecommerce_db port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal konek ke database:", err)
	}
	db.AutoMigrate(&User{})

	// Isi data dummy jika kosong
	var count int64
	db.Model(&User{}).Count(&count)
	if count == 0 {
		db.Create(&User{Name: "Ibra", Email: "ibra@database.com"})
		db.Create(&User{Name: "Budi", Email: "budi@database.com"})
	}

	// 3. NYALAKAN SERVER gRPC DI BACKGROUND (PORT 50051)
	go func() {
		lis, err := net.Listen("tcp", ":50051")
		if err != nil {
			log.Fatalf("Gagal mendengarkan port gRPC: %v", err)
		}

		s := grpc.NewServer()
		pb.RegisterUserServiceServer(s, &grpcServer{db: db})

		log.Println("Server gRPC User Service berjalan di port 50051...")
		if err := s.Serve(lis); err != nil {
			log.Fatalf("Gagal menjalankan server gRPC: %v", err)
		}
	}()

	// 4. NYALAKAN SERVER HTTP FIBER SEPERTI BIASA (PORT 8001)
	app := fiber.New()
	app.Get("/users/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		var user User
		if err := db.First(&user, id).Error; err != nil {
			return c.Status(404).JSON(fiber.Map{"message": "User tidak ditemukan"})
		}
		return c.JSON(user)
	})

	log.Println("HTTP User Service berjalan di port 8001...")
	log.Fatal(app.Listen(":8001"))
}