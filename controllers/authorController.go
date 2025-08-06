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

// Yazar ekleme (Create)
func CreateAuthor(c *fiber.Ctx) error {
    var author models.Author

    if err := c.BodyParser(&author); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Geçersiz veri"})
    }

    author.ID = primitive.NewObjectID()

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    _, err := config.AuthorCollection.InsertOne(ctx, author)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Yazar eklenemedi"})
    }

    return c.JSON(author)
}

// Yazarları listeleme (Read)
func GetAuthors(c *fiber.Ctx) error {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    cursor, err := config.AuthorCollection.Find(ctx, bson.M{})
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Yazarlar alınamadı"})
    }
    defer cursor.Close(ctx)

    var authors []models.Author
    if err := cursor.All(ctx, &authors); err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Veriler çözümlenemedi"})
    }

    return c.JSON(authors)
}

// Yazar güncelleme (Update)
func UpdateAuthor(c *fiber.Ctx) error {
    authorID := c.Params("id")
    objID, err := primitive.ObjectIDFromHex(authorID)
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Geçersiz ID"})
    }

    var updateData models.Author
    if err := c.BodyParser(&updateData); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Geçersiz veri"})
    }

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    update := bson.M{
        "$set": bson.M{
            "name": updateData.Name,
            "bio":  updateData.Bio,
        },
    }

    _, err = config.AuthorCollection.UpdateOne(ctx, bson.M{"_id": objID}, update)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Yazar güncellenemedi"})
    }

    return c.JSON(fiber.Map{"message": "Yazar güncellendi"})
}

// Yazar silme (Delete)
func DeleteAuthor(c *fiber.Ctx) error {
    authorID := c.Params("id")
    objID, err := primitive.ObjectIDFromHex(authorID)
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Geçersiz ID"})
    }

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    _, err = config.AuthorCollection.DeleteOne(ctx, bson.M{"_id": objID})
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Yazar silinemedi"})
    }

    return c.JSON(fiber.Map{"message": "Yazar silindi"})
}
