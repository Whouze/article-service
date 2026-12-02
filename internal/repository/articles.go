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

// dibantu AI untuk membuat pgErrors agar bisa menyesuaikan error dari PostgreSQL
func (r *ArticleRepository) CreateArticle(ctx context.Context, article *models.Articles) error {
	err := r.db.QueryRowContext(ctx,
		"INSERT INTO articles (id,author_id,title,body) VALUES ($1, $2, $3, $4) RETURNING created_at",
		article.ID, article.AuthorID, article.Title, article.Body,
	).Scan(&article.CreatedAt)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" { // foreign_key_violation
		return models.ErrAuthorNotFound // handler ubah jadi 404/422, bukan 500
	}

	return err
}

// dibantu AI untuk membuat sebuah filter listArticles agar bisa menyesuaikan query dan pagination yang diinginkan
func (r *ArticleRepository) ListArticles(ctx context.Context, filter ListFilter) ([]ArticleRow, error) {
	var (
		where []string
		args  []any
	)

	arg := func(value any) string {
		args = append(args, value)
		return fmt.Sprintf("$%d", len(args))
	}

	limitP := arg(filter.Limit + 1)

	var sqlStr string
	if filter.AuthorName != "" {
		conds := append([]string{"a.author_id = x.id"}, where...)
		nameP := arg(filter.AuthorName)
		sqlStr = `
			SELECT t.id, t.title, t.body, t.created_at, au.id, au.name
			FROM (
				SELECT p.*
				FROM authors x
				CROSS JOIN LATERAL (
					SELECT a.id, a.author_id, a.title, a.body, a.created_at
					FROM articles a
					WHERE ` + strings.Join(conds, " AND ") + `
					ORDER BY a.created_at DESC, a.id DESC
					LIMIT ` + limitP + `
				) p
				WHERE x.name = ` + nameP + `
				ORDER BY p.created_at DESC, p.id DESC
				LIMIT ` + limitP + `
			) t
			JOIN authors au ON au.id = t.author_id
			ORDER BY t.created_at DESC, t.id DESC`
	} else {
		sqlStr = `
			SELECT a.id, a.title, a.body, a.created_at, au.id, au.name
			FROM articles a
			JOIN authors au ON au.id = a.author_id`
		if len(where) > 0 {
			sqlStr += " WHERE " + strings.Join(where, " AND ")
		}
		sqlStr += " ORDER BY a.created_at DESC, a.id DESC LIMIT " + limitP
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
		SELECT a.id, a.title, a.body, a.created_at, au.author_id, au.name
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

// disarankan dari AI menggunakan Article row ketimbang models Articles, supaya bisa mengembalikan author id dan author name
func (r *ArticleRepository) GetArticleByID(ctx context.Context, id uuid.UUID) (*ArticleRow, error) {
	var x ArticleRow
	err := r.db.QueryRowContext(ctx, `
		SELECT a.id, a.author_id, au.name, a.title, a.body, a.created_at
		FROM articles a
		JOIN authors au ON au.id = a.author_id
		WHERE a.id = $1`, id,
	).Scan(&x.ID, &x.AuthorID, &x.AuthorName, &x.Title, &x.Body, &x.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrArticleNotFound
		}
		return nil, err
	}
	return &x, nil
}

func (r *ArticleRepository) UpdateArticleRequest(ctx context.Context, article *models.Articles) error {
	err := r.db.QueryRowContext(ctx,
		"UPDATE articles SET title = $1, body = $2 WHERE id = $3 RETURNING author_id, created_at",
		article.Title, article.Body, article.ID,
	).Scan(&article.AuthorID, &article.CreatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.ErrArticleNotFound
		}
		return nil
	}

	return err
}
