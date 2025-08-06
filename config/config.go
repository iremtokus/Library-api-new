package config

import (
    "context"
    "fmt"
    "log"
    "time"

    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"
)

var DB *mongo.Client
var UserCollection *mongo.Collection
var BookCollection *mongo.Collection // ✅ Kitap koleksiyonu eklendi
var AuthorCollection *mongo.Collection

func ConnectDB() {
    // MongoDB bağlantı URI'si (gerektiğinde .env ile yönetilebilir)
    uri := "mongodb://localhost:27017"

    // Bağlantı ayarları
    clientOptions := options.Client().ApplyURI(uri)

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    client, err := mongo.Connect(ctx, clientOptions)
    if err != nil {
        log.Fatal("❌ MongoDB bağlantı hatası:", err)
    }

    // Bağlantı testi
    err = client.Ping(ctx, nil)
    if err != nil {
        log.Fatal("❌ MongoDB ping hatası:", err)
    }

    fmt.Println("✅ MongoDB bağlantısı başarılı!")

    DB = client
    UserCollection = DB.Database("library_api").Collection("users")
    BookCollection = DB.Database("library_api").Collection("books") // ✅ Kitap koleksiyonu
    AuthorCollection = DB.Database("library_api").Collection("authors")
}

