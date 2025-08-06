package routes

import (
    "library-api-new/controllers"
    "library-api-new/middleware"
    "github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
    // Auth endpoints
    app.Post("/register", controllers.Register)
    app.Post("/login", controllers.Login)

    // Protected route (JWT middleware ile)
    app.Get("/me", middleware.JWTProtected, controllers.Me)

    // Books CRUD (JWT korumalı)
    app.Post("/books", middleware.JWTProtected, controllers.CreateBook)
    app.Get("/books", middleware.JWTProtected, controllers.GetBooks)
    app.Put("/books/:id", middleware.JWTProtected, controllers.UpdateBook)
    app.Delete("/books/:id", middleware.JWTProtected, controllers.DeleteBook)

    // Borrow & Return endpoints
    app.Post("/books/:bookId/borrow", middleware.JWTProtected, controllers.BorrowBook)
    app.Post("/books/:bookId/return", middleware.JWTProtected, controllers.ReturnBook)
    // Authors CRUD (JWT korumalı)
app.Post("/authors", middleware.JWTProtected, controllers.CreateAuthor)
app.Get("/authors", middleware.JWTProtected, controllers.GetAuthors)
app.Put("/authors/:id", middleware.JWTProtected, controllers.UpdateAuthor)
app.Delete("/authors/:id", middleware.JWTProtected, controllers.DeleteAuthor)
app.Get("/admin/borrowed", middleware.JWTProtected, controllers.GetBorrowedBooks)

}



