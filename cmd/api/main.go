// @title BFF API
// @version 1.0
// @description API BFF em Go consumindo MongoDB Atlas
// @host localhost:8080
// @BasePath /

package main

import (
	"bff/internal/config"
	"bff/internal/handler"
	"bff/internal/repository"
	"bff/internal/service"
	"context"
	"log"

	_ "bff/docs" // Import necessário para o Swagger funcionar

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	// Carrega configurações do .env
	cfg := config.Load()

	ctx := context.Background()

	clientOptions := options.Client().ApplyURI(cfg.MongoURI)

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatal(err)
	}

	db := client.Database(cfg.DatabaseName)

	movieRepo := repository.NewMovieRepository(db)
	movieService := service.NewMovieService(movieRepo)
	movieHandler := handler.NewMovieHandler(movieService)

	r := gin.Default()

	// Configuração CORS para permitir requisições do Swagger UI
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	r.GET("/movies", movieHandler.ListMovies)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	log.Printf("Starting server on port %s", cfg.ServerPort)
	r.Run(":" + cfg.ServerPort)
}
