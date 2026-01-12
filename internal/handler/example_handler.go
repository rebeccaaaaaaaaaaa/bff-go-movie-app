package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ExampleHandler struct {
	// service *service.ExampleService
}

func NewExampleHandler() *ExampleHandler {
	return &ExampleHandler{}
}

// GetAll godoc
// @Summary Get all examples
// @Description Get all examples from database
// @Tags examples
// @Produce json
// @Success 200 {object} map[string]string
// @Router /examples [get]
func (h *ExampleHandler) GetAll(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Example handler",
	})
}
