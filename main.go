package main

import (
    "fmt"
    "log"

    "library-api-new/config"
    "library-api-new/routes"

    "github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
    // MongoDB bağlantısı
    config.ConnectDB()
    fmt.Println("✅ MongoDB bağlantısı başarılı!")

    // Fiber uygulaması başlat
    app := fiber.New()

	 // CORS middleware
	 app.Use(cors.New(cors.Config{
        AllowOrigins: "*", // Geliştirme için herkese açık
        AllowHeaders: "Origin, Content-Type, Accept, Authorization",
    }))

    // Rotaları ayarla
    routes.SetupRoutes(app)

    // Sunucuyu başlat
    if err := app.Listen(":3000"); err != nil {
        log.Fatal("❌ Sunucu başlatılamadı:", err)
    }
}




