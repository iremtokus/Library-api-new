package controllers

import (
    "context"
    "library-api-new/config"
    "library-api-new/models"
    "time"

    "github.com/gofiber/fiber/v2"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

func Me(c *fiber.Ctx) error {
    // Middleware'de "userId" olarak set edilmişse aynı key kullanılmalı
    userID := c.Locals("userId").(string)
    objID, _ := primitive.ObjectIDFromHex(userID)

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    var user models.User
    if err := config.UserCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&user); err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Kullanıcı bulunamadı"})
    }

    // Şifre alanını response'dan çıkar
    user.Password = ""

    return c.JSON(user)
}

