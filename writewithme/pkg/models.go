package pkg

import (
	"database/sql"
	"html/template"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

// User represents a user in the database
type User struct {
	ID          string
	Username    string
	Email       string
	Password    []byte
	Fullname    string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
	LastLoginAt *time.Time
}

// Document represents a document in the database
type Document struct {
	ID         string
	Title      string
	Content    string
	OwnerID    string
	IsPublic   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
	LastEditBy *string
	LastEditAt *time.Time
}

type service struct {
	templateCache      map[string]*template.Template
	isProduction       bool
	router             *gin.Engine
	logger             zerolog.Logger
	basePath           string
	httpServer         *http.Server
	db                 *sql.DB
	userRepository     *UserRepository
	documentRepository *DocumentRepository
}
