package model

// ErrorResponse representa uma resposta de erro da API
type ErrorResponse struct {
	Error   string `json:"error" example:"Erro ao buscar filmes"`
	Message string `json:"message" example:"Não foi possível conectar ao banco de dados"`
	Code    int    `json:"code" example:"500"`
}
