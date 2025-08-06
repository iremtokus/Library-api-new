package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Book struct {
    ID        primitive.ObjectID   `bson:"_id,omitempty" json:"id,omitempty"`
    Title     string               `bson:"title" json:"title"`
    Authors   []primitive.ObjectID `bson:"authors" json:"authors"` // Yazar referansları
    Available bool                 `bson:"available" json:"available"` // Kitap müsait mi?
    Borrower  primitive.ObjectID   `bson:"borrower,omitempty" json:"borrower,omitempty"` // Kitabı alan kullanıcı
}
