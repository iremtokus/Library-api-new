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

// Kitap ödünç alma
func BorrowBook(c *fiber.Ctx) error {
    userID := c.Locals("userId").(string)
    bookID := c.Params("bookId")

    userObjID, _ := primitive.ObjectIDFromHex(userID)
    bookObjID, _ := primitive.ObjectIDFromHex(bookID)

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    // Kullanıcıyı bul
    var user models.User
    if err := config.UserCollection.FindOne(ctx, bson.M{"_id": userObjID}).Decode(&user); err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Kullanıcı bulunamadı"})
    }

    // 5 kitap sınırı kontrolü
    if len(user.Books) >= 5 {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Maksimum 5 kitap alınabilir"})
    }

    // Kitabı bul
    var book models.Book
    if err := config.BookCollection.FindOne(ctx, bson.M{"_id": bookObjID}).Decode(&book); err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Kitap bulunamadı"})
    }

    // Kitap başka kullanıcıda mı kontrol et
    if !book.Available {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Kitap başka kullanıcıda"})
    }

    // Kitabı kullanıcıya ekle
    user.Books = append(user.Books, bookObjID)
    _, err := config.UserCollection.UpdateOne(ctx, bson.M{"_id": userObjID}, bson.M{"$set": bson.M{"books": user.Books}})
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Kullanıcı kitap güncelleme hatası"})
    }

    // Kitabı güncelle (available=false ve borrower=user)
    _, err = config.BookCollection.UpdateOne(ctx, bson.M{"_id": bookObjID}, bson.M{"$set": bson.M{"available": false, "borrower": userObjID}})
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Kitap güncelleme hatası"})
    }

    return c.JSON(fiber.Map{"message": "Kitap ödünç alındı"})
}

// Kitap iade etme
func ReturnBook(c *fiber.Ctx) error {
    userID := c.Locals("userId").(string)
    bookID := c.Params("bookId")

    userObjID, _ := primitive.ObjectIDFromHex(userID)
    bookObjID, _ := primitive.ObjectIDFromHex(bookID)

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    // Kullanıcıyı bul
    var user models.User
    if err := config.UserCollection.FindOne(ctx, bson.M{"_id": userObjID}).Decode(&user); err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Kullanıcı bulunamadı"})
    }

    // Kitabı kullanıcının listesinde bul ve çıkar
    updatedBooks := []primitive.ObjectID{}
    found := false
    for _, b := range user.Books {
        if b != bookObjID {
            updatedBooks = append(updatedBooks, b)
        } else {
            found = true
        }
    }
    if !found {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Bu kitap kullanıcıda değil"})
    }

    // Kullanıcının kitap listesini güncelle
    _, err := config.UserCollection.UpdateOne(ctx, bson.M{"_id": userObjID}, bson.M{"$set": bson.M{"books": updatedBooks}})
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Kullanıcı güncellenemedi"})
    }

    // Kitabı tekrar müsait hale getir
    _, err = config.BookCollection.UpdateOne(ctx, bson.M{"_id": bookObjID}, bson.M{"$set": bson.M{"available": true, "borrower": nil}})
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Kitap güncellenemedi"})
    }

    return c.JSON(fiber.Map{"message": "Kitap iade edildi"})
}
