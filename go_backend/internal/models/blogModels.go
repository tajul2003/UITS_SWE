package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Blog struct {
	ID          primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Title       string             `json:"title" binding:"required"`
	Description string             `json:"description" binding:"required"`
	UserID      string             `json:"userId" binding:"required"`
}
