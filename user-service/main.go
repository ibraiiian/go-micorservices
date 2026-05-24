package main

import (
	"fmt"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Tambahkan gorm.Model agar ID otomatis dibuatkan oleh Database
type User struct {
	ID    uint   `json:"id" gorm:"primaryKey"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func main() {
	// 1. Koneksi ke Database PostgreSQL di dalam Docker
	// Perhatikan 'host=db' ini merujuk ke nama service database di docker-compose.yml
	dsn := "host=db user=root password=secretpassword dbname=ecommerce_db port=5432 sslmode=disable"
	db, err := connectDB(dsn)
	if err != nil {
		log.Fatal("Gagal konek ke database:", err)
	}

	// 2. AutoMigrate: GORM akan otomatis membuatkan tabel 'users' di database
	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatal("Gagal migrasi database:", err)
	}

	// 3. Masukkan data dummy jika tabel masih kosong
	var count int64
	db.Model(&User{}).Count(&count)
	if count == 0 {
		db.Create(&User{Name: "Ibra", Email: "ibra@database.com"})
		db.Create(&User{Name: "Budi", Email: "budi@database.com"})
		log.Println("Data awal berhasil dimasukkan ke Database!")
	}

	app := fiber.New(fiber.Config{
		ReadBufferSize: 64 * 1024,
	})

	// 4. Endpoint ambil data dari Database beneran
	app.Get("/users/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		var user User

		// Cari user di database (Setara dengan: SELECT * FROM users WHERE id = ?)
		result := db.First(&user, id)

		// Jika error / data tidak ketemu
		if result.Error != nil {
			return c.Status(404).JSON(fiber.Map{
				"message": "User tidak ditemukan di Database",
			})
		}

		return c.JSON(user)
	})

	log.Println("User Service berjalan di port 8001...")
	log.Fatal(app.Listen(":8001"))
}

func connectDB(dsn string) (*gorm.DB, error) {
	var lastErr error

	for attempt := 1; attempt <= 10; attempt++ {
		db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			return db, nil
		}

		lastErr = err
		log.Printf("Database belum siap, mencoba lagi (%d/10): %v", attempt, err)
		time.Sleep(2 * time.Second)
	}

	return nil, fmt.Errorf("database tidak siap setelah beberapa percobaan: %w", lastErr)
}
