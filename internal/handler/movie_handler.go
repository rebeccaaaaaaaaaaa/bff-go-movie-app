package handler

import (
	"bff/internal/model"
	"bff/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type MovieHandler struct {
	service *service.MovieService
}

func NewMovieHandler(s *service.MovieService) *MovieHandler {
	return &MovieHandler{service: s}
}

// ListMovies godoc
// @Summary Lista filmes (sample_mflix.movies)
// @Description Retorna filmes da base sample_mflix
// @Tags Movies
// @Produce json
// @Success 200 {array} model.Movie
// @Failure 500 {object} model.ErrorResponse
// @Router /movies [get]
func (h *MovieHandler) ListMovies(c *gin.Context) {
	movies, err := h.service.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{
			Error:   "Erro ao buscar filmes",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, movies)
}
