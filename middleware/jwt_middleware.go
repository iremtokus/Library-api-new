package middleware

import (
    "strings"
    "library-api-new/utils"
    "github.com/gofiber/fiber/v2"
)

func JWTProtected(c *fiber.Ctx) error {
    authHeader := c.Get("Authorization")

    if authHeader == "" {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Authorization header gerekli"})
    }

    // "Bearer " kısmını temizle
    token := strings.TrimPrefix(authHeader, "Bearer ")
    if token == authHeader { // Bearer yoksa
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Bearer token formatı hatalı"})
    }

    // Token doğrulama
    userID, err := utils.ValidateJWT(token)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Geçersiz veya süresi dolmuş token"})
    }

    // Kullanıcı ID'yi context'e ekle
    c.Locals("userId", userID)
    return c.Next()
}
