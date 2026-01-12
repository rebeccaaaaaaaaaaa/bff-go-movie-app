package model

import "go.mongodb.org/mongo-driver/bson/primitive"

// Movie representa um filme da collection sample_mflix.movies
type Movie struct {
	ID       primitive.ObjectID `json:"_id" bson:"_id"`
	Title    string             `json:"title" bson:"title" example:"The Godfather"`
	Year     int                `json:"year,omitempty" bson:"year" example:"1972"`
	Plot     string             `json:"plot,omitempty" bson:"plot" example:"The aging patriarch of an organized crime dynasty transfers control of his clandestine empire to his reluctant son."`
	Genres   []string           `json:"genres,omitempty" bson:"genres" example:"Crime,Drama"`
	Runtime  int                `json:"runtime,omitempty" bson:"runtime" example:"175"`
	Cast     []string           `json:"cast,omitempty" bson:"cast" example:"Marlon Brando,Al Pacino"`
	Director string             `json:"director,omitempty" bson:"director" example:"Francis Ford Coppola"`
	Rated    string             `json:"rated,omitempty" bson:"rated" example:"R"`
}
