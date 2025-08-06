package controllers

import (
    "context"
    "fmt"
    "time"

    "library-api-new/config"
    "library-api-new/models"
    "library-api-new/utils"

    "github.com/gofiber/fiber/v2"
    "golang.org/x/crypto/bcrypt"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

// Kullanıcı kaydı (Register)
func Register(c *fiber.Ctx) error {
    var user models.User
    if err := c.BodyParser(&user); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Geçersiz istek"})
    }

    fmt.Println("📌 Kayıt olurken gelen şifre:", user.Password)
    hash, _ := bcrypt.GenerateFromPassword([]byte(user.Password), 14)
    user.Password = string(hash)

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    count, _ := config.UserCollection.CountDocuments(ctx, bson.M{"email": user.Email})
    if count > 0 {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Bu email zaten kayıtlı"})
    }

    _, err := config.UserCollection.InsertOne(ctx, user)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Kayıt başarısız"})
    }

    return c.JSON(fiber.Map{"message": "Kayıt başarılı!"})
}

// Kullanıcı girişi (Login)
func Login(c *fiber.Ctx) error {
    var data map[string]string
    if err := c.BodyParser(&data); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Geçersiz istek"})
    }

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    var user models.User
    err := config.UserCollection.FindOne(ctx, bson.M{"email": data["email"]}).Decode(&user)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Email veya şifre yanlış"})
    }

    if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(data["password"])) != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Email veya şifre yanlış"})
    }

    token, _ := utils.GenerateJWT(user.ID.Hex())
    return c.JSON(fiber.Map{
        "message": "Giriş başarılı!",
        "token":   token,
    })
}

// Profil bilgisi (Me)
func GetProfile(c *fiber.Ctx) error {
    userID := c.Locals("userId").(string) // Middleware'den gelen ID'yi al

    objID, _ := primitive.ObjectIDFromHex(userID)

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    var user models.User
    err := config.UserCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&user)
    if err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Kullanıcı bulunamadı"})
    }

    return c.JSON(fiber.Map{
        "id":    user.ID,
        "email": user.Email,
    })
}


	
