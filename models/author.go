package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Author struct {
    ID   primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
    Name string             `bson:"name" json:"name"`
    Bio  string             `bson:"bio,omitempty" json:"bio,omitempty"`
}
