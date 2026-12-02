package repository

import (
	"article-service/internal/models"
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgconn"
)

type ListFilter struct {
	AuthorName string
	Query      string
	Cursor     *Cursor
	Limit      int
}

type Cursor struct {
	CreatedAt time.Time
	ID        uuid.UUID
}

type ArticleRow struct {
	ID         uuid.UUID
	AuthorID   uuid.UUID
	AuthorName string
	Title      string
	Body       string
	CreatedAt  time.Time
}

type ArticleRepository struct {
	db *sql.DB
}

func NewArticleRepository(db *sql.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

var (
	ErrArticleNotFound = errors.New("article not found")
)

// dibantu AI untuk membuat pgErrors agar bisa menyesuaikan error dari PostgreSQL
func (r *ArticleRepository) CreateArticle(ctx context.Context, article *models.Articles) error {
	err := r.db.QueryRowContext(ctx,
		"INSERT INTO articles (id,author_id,title,content) VALUES ($1, $2, $3, $4)",
		article.ID, article.AuthorID, article.Title, article.Body,
	).Scan(&article.CreatedAt)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" { // foreign_key_violation
		return ErrAuthorNotFound // handler ubah jadi 404/422, bukan 500
	}

	return err
}

// dibantu AI untuk membuat sebuah filter listArticles agar bisa menyesuaikan query dan pagination yang diinginkan
func (r *ArticleRepository) listArticles(ctx context.Context, filter ListFilter) ([]ArticleRow, error) {
	var (
		where []string
		args  []any
	)

	arg := func(value any) string {
		args = append(args, value)
		return fmt.Sprintf("$%d", len(args))
	}

	if filter.AuthorName != "" {
		where = append(where,
			"a.author_id IN (SELECT id FROM authors WHERE name = "+arg(filter.AuthorName)+")")
	}
	if filter.Query != "" {
		where = append(where,
			"a.search_vec @@ plainto_tsquery('simple', "+arg(filter.Query)+")")
	}
	if filter.Cursor != nil {
		where = append(where,
			"(a.created_at, a.id) < ("+arg(filter.Cursor.CreatedAt)+", "+arg(filter.Cursor.ID)+")",
		)
	}

	sqlQuery := `
		SELECT a.id, a.title, a.content, a.created_at, au.author_id, au.name
		FROM articles a
		JOIN authors au ON a.author_id = au.id
	`
	if len(where) > 0 {
		sqlQuery += " WHERE " + strings.Join(where, " AND ")
	}

	sqlQuery += " ORDER BY a.created_at DESC, a.id DESC LIMIT " + arg(filter.Limit+1)

	rows, err := r.db.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ArticleRow, 0, filter.Limit+1)
	for rows.Next() {
		var x ArticleRow
		if err := rows.Scan(&x.ID, &x.Title, &x.Body, &x.CreatedAt,
			&x.AuthorID, &x.AuthorName); err != nil {
			return nil, err
		}
		out = append(out, x)
	}

	return out, rows.Err()
}

func (r *ArticleRepository) UpdateArticle(ctx context.Context, article *models.Articles) error {
	err := r.db.QueryRowContext(ctx,
		"UPDATE articles SET title = $1, content = $2 WHERE id = $3",
		article.Title, article.Body, article.ID,
	).Scan(&article.AuthorID, &article.CreatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrArticleNotFound
		}
		return nil
	}

	return err
}
