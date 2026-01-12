package service

import (
	"bff/internal/repository"
	"context"

	"go.mongodb.org/mongo-driver/bson"
)

type MovieService struct {
	repo *repository.MovieRepository
}

func NewMovieService(repo *repository.MovieRepository) *MovieService {
	return &MovieService{repo: repo}
}

func (s *MovieService) List(ctx context.Context) ([]bson.M, error) {
	return s.repo.FindAll(ctx)
}
