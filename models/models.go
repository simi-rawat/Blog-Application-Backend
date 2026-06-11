package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID       primitive.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	Name     string             `bson:"name" json:"name"`
	Username string             `bson:"username" json:"username"`
	Password string             `bson:"password" json:"password"`
}

type Token struct {
	ID    primitive.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	Token string             `bson:"token" json:"token"`
}

type Post struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	Title       string             `bson:"title" json:"title"`
	Description string             `bson:"description" json:"description"`
	Picture     string             `bson:"picture,omitempty" json:"picture,omitempty"`
	Username    string             `bson:"username" json:"username"`
	Categories  []string           `bson:"categories,omitempty" json:"categories,omitempty"`
	CreatedDate time.Time          `bson:"createdDate" json:"createdDate"`
}

type Comment struct {
	ID       primitive.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	Name     string             `bson:"name" json:"name"`
	PostID   string             `bson:"postId" json:"postId"`
	Date     string             `bson:"date" json:"date"`
	Comments string             `bson:"comments" json:"comments"`
}
