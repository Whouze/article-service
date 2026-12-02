package repository

import (
	"article-service/internal/models"
	"context"
	"database/sql"

	"errors"

	"github.com/google/uuid"
)

type AuthorRepository struct {
	db *sql.DB
}

var (
	ErrAuthorNotFound = errors.New("author not found")
)

func NewAuthorRepository(db *sql.DB) *AuthorRepository {
	return &AuthorRepository{db: db}
}

func (r *AuthorRepository) CreateAuthor(ctx context.Context, author *models.Author) error {
	// Implementasi untuk menyimpan author ke database
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO authors (id, name) VALUES ($1, $2)",
		author.ID, author.Name)

	return err
}

// dibantu AI untuk menerjemahkan Find dari GORM ke SQL
func (r *AuthorRepository) ListAuthors(ctx context.Context, limit int, offset int) ([]*models.Author, error) {
	var authors []*models.Author
	rows, err := r.db.QueryContext(ctx,
		"SELECT id, name FROM authors LIMIT $1 OFFSET $2",
		limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var author models.Author
		err := rows.Scan(
			&author.ID,
			&author.Name)

		if err != nil {
			return nil, err
		}

		authors = append(authors, &author)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return authors, rows.Err()
}

func (r *AuthorRepository) GetAuthorByID(ctx context.Context, id uuid.UUID) (*models.Author, error) {
	var author models.Author
	err := r.db.QueryRowContext(ctx,
		"SELECT id, name FROM authors WHERE id = $1", id).
		Scan(&author.ID, &author.Name)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrAuthorNotFound
		}
		return nil, err
	}

	return &author, nil
}
