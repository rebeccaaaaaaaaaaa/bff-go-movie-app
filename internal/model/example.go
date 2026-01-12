package model

import "go.mongodb.org/mongo-driver/v2/bson"

type Example struct {
	ID   bson.ObjectID `json:"id" bson:"_id,omitempty"`
	Name string        `json:"name" bson:"name"`
}
