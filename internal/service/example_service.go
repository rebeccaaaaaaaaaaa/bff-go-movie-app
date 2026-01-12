package service

import (
	"context"
)

type ExampleService struct {
	// repository *repository.ExampleRepository
}

func NewExampleService() *ExampleService {
	return &ExampleService{}
}

func (s *ExampleService) GetAll(ctx context.Context) ([]interface{}, error) {
	// Implement your business logic here
	return []interface{}{}, nil
}
