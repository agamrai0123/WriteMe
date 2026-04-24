package pkg

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

// UserRepository handles all database operations for users
type UserRepository struct {
	db *sql.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// CreateUser creates a new user in the database
func (r *UserRepository) CreateUser(username, email, fullname string, passwordHash []byte) (*User, error) {
	user := &User{
		ID:        uuid.New().String(),
		Username:  username,
		Email:     email,
		Fullname:  fullname,
		Password:  passwordHash,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	query := `
		INSERT INTO users (id, username, email, password_hash, full_name, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		user.ID,
		user.Username,
		user.Email,
		user.Password,
		user.Fullname,
		user.IsActive,
		user.CreatedAt,
		user.UpdatedAt,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		// Check for unique constraint violation
		if err.Error() == `pq: duplicate key value violates unique constraint "users_username_key"` {
			return nil, ErrUserAlreadyExists
		}
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// GetUserByUsername retrieves a user by username
func (r *UserRepository) GetUserByUsername(username string) (*User, error) {
	user := &User{}

	query := `
		SELECT id, username, email, password_hash, full_name, is_active, created_at, updated_at, last_login_at
		FROM users
		WHERE username = $1
	`

	var lastLoginAt sql.NullTime
	err := r.db.QueryRow(query, username).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.Password,
		&user.Fullname,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
		&lastLoginAt,
	)

	if err == sql.ErrNoRows {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if lastLoginAt.Valid {
		user.LastLoginAt = &lastLoginAt.Time
	}

	return user, nil
}

// GetUserByEmail retrieves a user by email
func (r *UserRepository) GetUserByEmail(email string) (*User, error) {
	user := &User{}

	query := `
		SELECT id, username, email, password_hash, full_name, is_active, created_at, updated_at, last_login_at
		FROM users
		WHERE email = $1
	`

	var lastLoginAt sql.NullTime
	err := r.db.QueryRow(query, email).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.Password,
		&user.Fullname,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
		&lastLoginAt,
	)

	if err == sql.ErrNoRows {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if lastLoginAt.Valid {
		user.LastLoginAt = &lastLoginAt.Time
	}

	return user, nil
}

// UpdateLastLogin updates the last login timestamp for a user
func (r *UserRepository) UpdateLastLogin(username string) error {
	query := `
		UPDATE users
		SET last_login_at = $1
		WHERE username = $2
	`

	_, err := r.db.Exec(query, time.Now(), username)
	if err != nil {
		return fmt.Errorf("failed to update last login: %w", err)
	}

	return nil
}

// UserExists checks if a user exists by username
func (r *UserRepository) UserExists(username string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)`
	err := r.db.QueryRow(query, username).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check user existence: %w", err)
	}
	return exists, nil
}

// EmailExists checks if an email is already registered
func (r *UserRepository) EmailExists(email string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`
	err := r.db.QueryRow(query, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check email existence: %w", err)
	}
	return exists, nil
}

var (
	ErrDocumentNotFound = errors.New("document not found")
)

// DocumentRepository handles all database operations for documents
type DocumentRepository struct {
	db *sql.DB
}

// NewDocumentRepository creates a new document repository
func NewDocumentRepository(db *sql.DB) *DocumentRepository {
	return &DocumentRepository{db: db}
}

// CreateDocument creates a new document
func (r *DocumentRepository) CreateDocument(title, content, ownerID string, isPublic bool) (*Document, error) {
	doc := &Document{
		ID:        uuid.New().String(),
		Title:     title,
		Content:   content,
		OwnerID:   ownerID,
		IsPublic:  isPublic,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	query := `
		INSERT INTO documents (id, title, content, owner_id, is_public, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		doc.ID,
		doc.Title,
		doc.Content,
		doc.OwnerID,
		doc.IsPublic,
		doc.CreatedAt,
		doc.UpdatedAt,
	).Scan(&doc.ID, &doc.CreatedAt, &doc.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create document: %w", err)
	}

	return doc, nil
}

// GetDocument retrieves a document by ID
func (r *DocumentRepository) GetDocument(id string) (*Document, error) {
	doc := &Document{}

	query := `
		SELECT id, title, content, owner_id, is_public, created_at, updated_at, last_edited_by, last_edited_at
		FROM documents
		WHERE id = $1
	`

	var lastEditBy sql.NullString
	var lastEditAt sql.NullTime

	err := r.db.QueryRow(query, id).Scan(
		&doc.ID,
		&doc.Title,
		&doc.Content,
		&doc.OwnerID,
		&doc.IsPublic,
		&doc.CreatedAt,
		&doc.UpdatedAt,
		&lastEditBy,
		&lastEditAt,
	)

	if err == sql.ErrNoRows {
		return nil, ErrDocumentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get document: %w", err)
	}

	if lastEditBy.Valid {
		doc.LastEditBy = &lastEditBy.String
	}
	if lastEditAt.Valid {
		doc.LastEditAt = &lastEditAt.Time
	}

	return doc, nil
}

// UpdateDocument updates document content
func (r *DocumentRepository) UpdateDocument(id, title, content, userID string) error {
	query := `
		UPDATE documents
		SET title = $1, content = $2, updated_at = $3, last_edited_by = $4, last_edited_at = $5
		WHERE id = $6
	`

	_, err := r.db.Exec(query, title, content, time.Now(), userID, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update document: %w", err)
	}

	return nil
}

// DeleteDocument deletes a document
func (r *DocumentRepository) DeleteDocument(id string) error {
	query := `DELETE FROM documents WHERE id = $1`
	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}
	return nil
}

// ListUserDocuments retrieves all documents owned by or shared with a user
func (r *DocumentRepository) ListUserDocuments(userID string) ([]Document, error) {
	query := `
		SELECT DISTINCT d.id, d.title, d.content, d.owner_id, d.is_public, d.created_at, d.updated_at, d.last_edited_by, d.last_edited_at
		FROM documents d
		LEFT JOIN document_collaborators dc ON d.id = dc.document_id
		WHERE d.owner_id = $1 OR dc.user_id = $1
		ORDER BY d.updated_at DESC
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list documents: %w", err)
	}
	defer rows.Close()

	var documents []Document
	for rows.Next() {
		var doc Document
		var lastEditBy sql.NullString
		var lastEditAt sql.NullTime

		err := rows.Scan(
			&doc.ID,
			&doc.Title,
			&doc.Content,
			&doc.OwnerID,
			&doc.IsPublic,
			&doc.CreatedAt,
			&doc.UpdatedAt,
			&lastEditBy,
			&lastEditAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan document: %w", err)
		}

		if lastEditBy.Valid {
			doc.LastEditBy = &lastEditBy.String
		}
		if lastEditAt.Valid {
			doc.LastEditAt = &lastEditAt.Time
		}

		documents = append(documents, doc)
	}

	return documents, nil
}
