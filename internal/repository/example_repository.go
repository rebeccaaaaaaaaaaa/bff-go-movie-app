package repository

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ExampleRepository struct {
	collection *mongo.Collection
}

func NewExampleRepository(db *mongo.Database) *ExampleRepository {
	return &ExampleRepository{
		collection: db.Collection("examples"),
	}
}

func (r *ExampleRepository) FindAll(ctx context.Context) ([]interface{}, error) {
	cursor, err := r.collection.Find(ctx, map[string]interface{}{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []interface{}
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	return results, nil
}
