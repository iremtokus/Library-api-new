package controllers

import (
    "context"
    "time"

    "library-api-new/config"
    "library-api-new/models"

    "github.com/gofiber/fiber/v2"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

// Kitap ekleme (Create)
func CreateBook(c *fiber.Ctx) error {
    var book models.Book

    if err := c.BodyParser(&book); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Geçersiz veri"})
    }

    book.ID = primitive.NewObjectID()
    book.Available = true // Yeni kitaplar varsayılan olarak müsait

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    _, err := config.BookCollection.InsertOne(ctx, book)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Kitap eklenemedi"})
    }

    return c.JSON(book)
}

// Tüm kitapları listeleme (Read)
func GetBooks(c *fiber.Ctx) error {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    cursor, err := config.BookCollection.Find(ctx, bson.M{})
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Kitaplar alınamadı"})
    }
    defer cursor.Close(ctx)

    var books []models.Book
    if err := cursor.All(ctx, &books); err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Veriler çözümlenemedi"})
    }

    return c.JSON(books)
}

// Kitap güncelleme (Update)
func UpdateBook(c *fiber.Ctx) error {
    bookID := c.Params("id")
    objID, err := primitive.ObjectIDFromHex(bookID)
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Geçersiz ID"})
    }

    var updateData models.Book
    if err := c.BodyParser(&updateData); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Geçersiz veri"})
    }

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    update := bson.M{
        "$set": bson.M{
            "title":     updateData.Title,
            "authors":   updateData.Authors,
            "available": updateData.Available,
            "borrower":  updateData.Borrower,
        },
    }

    _, err = config.BookCollection.UpdateOne(ctx, bson.M{"_id": objID}, update)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Kitap güncellenemedi"})
    }

    return c.JSON(fiber.Map{"message": "Kitap güncellendi"})
}

// Kitap silme (Delete)
func DeleteBook(c *fiber.Ctx) error {
    bookID := c.Params("id")
    objID, err := primitive.ObjectIDFromHex(bookID)
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Geçersiz ID"})
    }

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    _, err = config.BookCollection.DeleteOne(ctx, bson.M{"_id": objID})
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Kitap silinemedi"})
    }

    return c.JSON(fiber.Map{"message": "Kitap silindi"})
}
