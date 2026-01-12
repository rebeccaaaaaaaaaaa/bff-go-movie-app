# BFF - Backend For Frontend API

API BFF (Backend For Frontend) desenvolvida em Go consumindo MongoDB Atlas com documentação Swagger automática.

## 📋 Índice

- [Sobre o Projeto](#sobre-o-projeto)
- [Tecnologias](#tecnologias)
- [Estrutura do Projeto](#estrutura-do-projeto)
- [Pré-requisitos](#pré-requisitos)
- [Instalação](#instalação)
- [Configuração](#configuração)
- [Executando o Projeto](#executando-o-projeto)
- [API Endpoints](#api-endpoints)
- [Documentação Swagger](#documentação-swagger)
- [Modelos de Dados](#modelos-de-dados)
- [Arquitetura](#arquitetura)
- [Troubleshooting](#troubleshooting)

## 🎯 Sobre o Projeto

Este projeto é um BFF desenvolvido em Go que se conecta ao MongoDB Atlas e fornece uma API RESTful para consulta de filmes da base de dados `sample_mflix`. A aplicação segue padrões de arquitetura limpa com separação de responsabilidades em camadas (handler, service, repository).

### Características

- ✅ API RESTful com Gin Framework
- ✅ Integração com MongoDB Atlas
- ✅ Documentação Swagger automática
- ✅ Suporte a CORS
- ✅ Configuração via variáveis de ambiente
- ✅ Respostas de erro padronizadas
- ✅ Paginação de resultados

## 🚀 Tecnologias

- **[Go](https://golang.org/)** - Linguagem de programação
- **[Gin](https://github.com/gin-gonic/gin)** - Framework web HTTP
- **[MongoDB Driver](https://github.com/mongodb/mongo-go-driver)** - Cliente oficial MongoDB para Go
- **[Swaggo](https://github.com/swaggo/swag)** - Gerador de documentação Swagger
- **[godotenv](https://github.com/joho/godotenv)** - Gerenciamento de variáveis de ambiente
- **[CORS Middleware](https://github.com/gin-contrib/cors)** - Middleware CORS para Gin

## 📁 Estrutura do Projeto

```
.
├── cmd/
│   └── api/
│       └── main.go              # Ponto de entrada da aplicação
├── internal/
│   ├── config/
│   │   └── config.go            # Configurações e variáveis de ambiente
│   ├── db/
│   │   └── mongodb.go           # Conexão com MongoDB
│   ├── handler/
│   │   ├── movie_handler.go     # Handlers HTTP para movies
│   │   └── example_handler.go   # Handler de exemplo
│   ├── service/
│   │   └── movie_service.go     # Lógica de negócio
│   ├── repository/
│   │   └── movie_repository.go  # Acesso aos dados do MongoDB
│   └── model/
│       ├── get_movies_response.go # Modelo Movie
│       └── error_response.go      # Modelo de erro padronizado
├── docs/
│   ├── docs.go                  # Documentação Swagger gerada
│   ├── swagger.json             # Spec Swagger em JSON
│   └── swagger.yaml             # Spec Swagger em YAML
├── .env                         # Variáveis de ambiente (não commitado)
├── .gitignore                   # Arquivos ignorados pelo Git
├── go.mod                       # Dependências do módulo Go
├── go.sum                       # Checksums das dependências
└── README.md                    # Este arquivo
```

## 📦 Pré-requisitos

- **Go 1.21+** - [Download](https://golang.org/dl/)
- **MongoDB Atlas** - Conta gratuita em [mongodb.com/cloud/atlas](https://www.mongodb.com/cloud/atlas)
- **Git** - [Download](https://git-scm.com/downloads)

## 🔧 Instalação

### 1. Clone o repositório

```bash
git clone <url-do-repositorio>
cd alura-golang-stage-fim-cap02
```

### 2. Inicialize o módulo Go (se necessário)

```bash
go mod init bff
```

### 3. Instale as dependências

```bash
# MongoDB Driver
go get go.mongodb.org/mongo-driver/v2/mongo

# Gin Framework
go get github.com/gin-gonic/gin

# Swagger
go get github.com/swaggo/swag/cmd/swag
go get github.com/swaggo/gin-swagger
go get github.com/swaggo/files
go install github.com/swaggo/swag/cmd/swag@latest

# Variáveis de ambiente
go get github.com/joho/godotenv

# CORS
go get github.com/gin-contrib/cors

# Baixar dependências
go mod tidy
```

## ⚙️ Configuração

### 1. Crie o arquivo `.env` na raiz do projeto

```env
MONGO_URI=mongodb+srv://<usuario>:<senha>@<cluster>.mongodb.net/<database>?retryWrites=true&w=majority
DB_NAME=sample_mflix
SERVER_PORT=8080
```

**Exemplo:**

```env
MONGO_URI=mongodb+srv://rebecca:A3cfQ66gLRzmnnNS@rebecca.y3964xn.mongodb.net/sample_mflix?retryWrites=true&w=majority
DB_NAME=sample_mflix
SERVER_PORT=8080
```

### 2. Configure o MongoDB Atlas

1. Acesse [MongoDB Atlas](https://cloud.mongodb.com)
2. Crie um cluster gratuito
3. Carregue os dados de exemplo (sample_mflix)
4. Crie um usuário de banco de dados
5. Configure o IP na whitelist (ou use `0.0.0.0/0` para desenvolvimento)
6. Copie a connection string e adicione no `.env`

### 3. Gere a documentação Swagger

```bash
swag init --parseDependency --parseInternal -g cmd/api/main.go
```

## 🏃 Executando o Projeto

### Modo Desenvolvimento

```bash
go run cmd/api/main.go
```

### Build e Execução

```bash
# Compilar
go build -o bff.exe cmd/api/main.go

# Executar
./bff.exe
```

A aplicação estará disponível em: **http://localhost:8080**

## 🌐 API Endpoints

### GET /movies

Retorna uma lista de filmes do MongoDB.

**Request:**
```http
GET /movies HTTP/1.1
Host: localhost:8080
```

**Response 200 (Success):**
```json
[
  {
    "_id": "573a1390f29313caabcd42e8",
    "title": "The Godfather",
    "year": 1972,
    "plot": "The aging patriarch of an organized crime dynasty...",
    "genres": ["Crime", "Drama"],
    "runtime": 175,
    "cast": ["Marlon Brando", "Al Pacino"],
    "director": "Francis Ford Coppola",
    "rated": "R"
  }
]
```

**Response 500 (Error):**
```json
{
  "error": "Erro ao buscar filmes",
  "message": "connection timeout",
  "code": 500
}
```

### GET /swagger/index.html

Acessa a documentação interativa da API (Swagger UI).

## 📚 Documentação Swagger

A documentação completa da API está disponível via Swagger UI:

- **URL:** http://localhost:8080/swagger/index.html
- **Spec JSON:** http://localhost:8080/swagger/doc.json

### Como usar o Swagger UI

1. Acesse http://localhost:8080/swagger/index.html
2. Expanda o endpoint desejado (ex: GET /movies)
3. Clique em "Try it out"
4. Clique em "Execute"
5. Veja a resposta retornada

### Regenerar documentação

Sempre que alterar comentários de documentação nos handlers, execute:

```bash
swag init --parseDependency --parseInternal -g cmd/api/main.go
```

## 📊 Modelos de Dados

### Movie

```go
type Movie struct {
    ID       primitive.ObjectID `json:"_id" bson:"_id"`
    Title    string             `json:"title" bson:"title"`
    Year     int                `json:"year,omitempty" bson:"year"`
    Plot     string             `json:"plot,omitempty" bson:"plot"`
    Genres   []string           `json:"genres,omitempty" bson:"genres"`
    Runtime  int                `json:"runtime,omitempty" bson:"runtime"`
    Cast     []string           `json:"cast,omitempty" bson:"cast"`
    Director string             `json:"director,omitempty" bson:"director"`
    Rated    string             `json:"rated,omitempty" bson:"rated"`
}
```

### ErrorResponse

```go
type ErrorResponse struct {
    Error   string `json:"error"`
    Message string `json:"message"`
    Code    int    `json:"code"`
}
```

## 🏗️ Arquitetura

O projeto segue o padrão de **Arquitetura em Camadas**:

```
┌─────────────────────────────────────┐
│          HTTP Request               │
└─────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────┐
│   Handler Layer (movie_handler.go)  │  ← Controllers/Rotas HTTP
│   - Valida requisições              │
│   - Converte para JSON              │
└─────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────┐
│   Service Layer (movie_service.go)  │  ← Lógica de Negócio
│   - Regras de negócio               │
│   - Orquestração                    │
└─────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────┐
│ Repository Layer (movie_repository) │  ← Acesso a Dados
│   - Queries MongoDB                 │
│   - CRUD operations                 │
└─────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────┐
│         MongoDB Atlas               │
└─────────────────────────────────────┘
```

### Responsabilidades das Camadas

- **Handler:** Recebe requisições HTTP, valida entrada, chama o service, retorna resposta
- **Service:** Implementa lógica de negócio, orquestra chamadas ao repository
- **Repository:** Acessa o banco de dados, executa queries, retorna dados brutos
- **Model:** Define estruturas de dados compartilhadas

## 🐛 Troubleshooting

### Erro: "cannot find package"

```bash
go mod tidy
go mod download
```

### Erro: "swag: command not found"

```bash
go install github.com/swaggo/swag/cmd/swag@latest
# Adicione $GOPATH/bin ao PATH
```

### Swagger retorna 500

Certifique-se de que o import do pacote docs está presente:

```go
import _ "bff/docs"
```

Depois regenere:

```bash
swag init --parseDependency --parseInternal -g cmd/api/main.go
```

### Loading infinito no Swagger

- Verifique se o CORS está configurado
- Confirme que o limite de resultados está aplicado (`.SetLimit(10)`)
- Teste o endpoint diretamente: `curl http://localhost:8080/movies`

### Erro de conexão MongoDB

- Verifique se o `.env` está configurado corretamente
- Confirme que seu IP está na whitelist do MongoDB Atlas
- Teste a connection string no MongoDB Compass

### Porta 8080 já em uso

```bash
# Windows PowerShell
Get-Process -Id (Get-NetTCPConnection -LocalPort 8080).OwningProcess | Stop-Process

# Ou altere a porta no .env
SERVER_PORT=3000
```

## 📝 Notas Adicionais

- O arquivo `.env` está no `.gitignore` e **não deve ser commitado**
- A collection `movies` está limitada a 10 resultados para performance
- Use MongoDB v2 driver para compatibilidade com ServerAPI
- O projeto usa Go modules para gerenciamento de dependências

## 📄 Licença

Este projeto foi desenvolvido para fins educacionais.

---

**Desenvolvido com ❤️ usando Go e MongoDB Atlas**
