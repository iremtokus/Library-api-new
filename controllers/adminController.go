package controllers

import (
    "context"
    "library-api-new/config"
    "library-api-new/models"
    "time"

    "github.com/gofiber/fiber/v2"
    "go.mongodb.org/mongo-driver/bson"
)

func GetBorrowedBooks(c *fiber.Ctx) error {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    // Tüm kullanıcıları çek
    var users []models.User
    cursor, err := config.UserCollection.Find(ctx, bson.M{})
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Kullanıcılar alınamadı"})
    }
    defer cursor.Close(ctx)

    if err := cursor.All(ctx, &users); err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Veriler çözümlenemedi"})
    }

    // Kullanıcı ve kitap ilişkisini kur
    result := []fiber.Map{}
    for _, user := range users {
        borrowedBooks := []fiber.Map{} // Başlangıçta boş array

        for _, bookID := range user.Books {
            var book models.Book
            err := config.BookCollection.FindOne(ctx, bson.M{"_id": bookID}).Decode(&book)
            if err == nil {
                borrowedBooks = append(borrowedBooks, fiber.Map{
                    "id":    book.ID,
                    "title": book.Title,
                })
            }
        }

        result = append(result, fiber.Map{
            "user_id":   user.ID,
            "user_name": user.Name,
            "books":     borrowedBooks,
        })
    }

    return c.JSON(result)
}

