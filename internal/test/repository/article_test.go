package repository_test

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"article-service/internal/models"
	"article-service/internal/repository"
)

func setupArticleRepository(t *testing.T) (
	*repository.ArticleRepository,
	sqlmock.Sqlmock,
	func(),
) {
	t.Helper()

	db, mock, err := sqlmock.New()
	require.NoError(t, err)

	repo := repository.NewArticleRepository(db)

	cleanup := func() {
		db.Close()
	}

	return repo, mock, cleanup
}

func TestCreateArticle(t *testing.T) {
	repo, mock, cleanup := setupArticleRepository(t)
	defer cleanup()

	article := &models.Articles{
		ID:       uuid.New(),
		AuthorID: uuid.New(),
		Title:    "Belajar Golang",
		Body:     "Artikel tentang Golang",
	}

	now := time.Now()

	mock.ExpectQuery(regexp.QuoteMeta(
		`INSERT INTO articles (id, author_id, title, body)
         VALUES ($1, $2, $3, $4)
         RETURNING created_at`,
	)).
		WithArgs(
			article.ID,
			article.AuthorID,
			article.Title,
			article.Body,
		).
		WillReturnRows(
			sqlmock.NewRows([]string{"created_at"}).
				AddRow(now),
		)

	err := repo.CreateArticle(context.Background(), article)

	require.NoError(t, err)
	assert.Equal(t, now, article.CreatedAt)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestCreateArticle_AuthorNotFound(t *testing.T) {
	repo, mock, cleanup := setupArticleRepository(t)
	defer cleanup()

	article := &models.Articles{
		ID:       uuid.New(),
		AuthorID: uuid.New(),
		Title:    "Belajar Golang",
		Body:     "Artikel tentang Golang",
	}

	mock.ExpectQuery("INSERT INTO articles").
		WithArgs(
			article.ID,
			article.AuthorID,
			article.Title,
			article.Body,
		).
		WillReturnError(&pgconn.PgError{
			Code: "23503",
		})

	err := repo.CreateArticle(context.Background(), article)

	require.ErrorIs(t, err, models.ErrAuthorNotFound)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestCreateArticle_DatabaseError(t *testing.T) {
	repo, mock, cleanup := setupArticleRepository(t)
	defer cleanup()

	article := &models.Articles{
		ID:       uuid.New(),
		AuthorID: uuid.New(),
		Title:    "Belajar Golang",
		Body:     "Artikel tentang Golang",
	}

	mock.ExpectQuery("INSERT INTO articles").
		WithArgs(
			article.ID,
			article.AuthorID,
			article.Title,
			article.Body,
		).
		WillReturnError(errors.New("database error"))

	err := repo.CreateArticle(context.Background(), article)

	require.Error(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestListArticles(t *testing.T) {
	repo, mock, cleanup := setupArticleRepository(t)
	defer cleanup()

	articleID := uuid.New()
	authorID := uuid.New()
	now := time.Now()

	rows := sqlmock.NewRows([]string{
		"id",
		"title",
		"body",
		"created_at",
		"author_id",
		"author_name",
	}).
		AddRow(
			articleID,
			"Belajar Golang",
			"Artikel tentang Golang",
			now,
			authorID,
			"Abimanyu",
		)

	mock.ExpectQuery("SELECT a.id, a.title").
		WithArgs(11).
		WillReturnRows(rows)

	filter := repository.ListFilter{
		Limit: 10,
	}

	articles, err := repo.ListArticles(context.Background(), filter)

	require.NoError(t, err)
	require.Len(t, articles, 1)

	assert.Equal(t, articleID, articles[0].ID)
	assert.Equal(t, authorID, articles[0].AuthorID)
	assert.Equal(t, "Belajar Golang", articles[0].Title)
	assert.Equal(t, "Artikel tentang Golang", articles[0].Body)
	assert.Equal(t, "Abimanyu", articles[0].AuthorName)
	assert.Equal(t, now, articles[0].CreatedAt)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestListArticles_Empty(t *testing.T) {
	repo, mock, cleanup := setupArticleRepository(t)
	defer cleanup()

	rows := sqlmock.NewRows([]string{
		"id",
		"title",
		"body",
		"created_at",
		"author_id",
		"author_name",
	})

	mock.ExpectQuery("SELECT a.id, a.title").
		WithArgs(11).
		WillReturnRows(rows)

	filter := repository.ListFilter{
		Limit: 10,
	}

	articles, err := repo.ListArticles(context.Background(), filter)

	require.NoError(t, err)
	assert.Empty(t, articles)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestListArticles_WithFilters(t *testing.T) {
	repo, mock, cleanup := setupArticleRepository(t)
	defer cleanup()

	articleID := uuid.New()
	authorID := uuid.New()
	now := time.Now()

	rows := sqlmock.NewRows([]string{
		"id",
		"title",
		"body",
		"created_at",
		"author_id",
		"author_name",
	}).
		AddRow(
			articleID,
			"Belajar Golang",
			"Artikel tentang Golang",
			now,
			authorID,
			"Abimanyu",
		)

	// LIMIT + 1 = 11
	// AuthorName = $2
	// Query      = $3
	mock.ExpectQuery(`(?s).*au\.name = \$2.*a\.search_vec.*`).
		WithArgs(11, "Abimanyu", "golang").
		WillReturnRows(rows)

	filter := repository.ListFilter{
		Limit:      10,
		AuthorName: "Abimanyu",
		Query:      "golang",
	}

	articles, err := repo.ListArticles(context.Background(), filter)

	require.NoError(t, err)
	require.Len(t, articles, 1)

	assert.Equal(t, "Abimanyu", articles[0].AuthorName)
	assert.Equal(t, "Belajar Golang", articles[0].Title)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestListArticles_QueryError(t *testing.T) {
	repo, mock, cleanup := setupArticleRepository(t)
	defer cleanup()

	mock.ExpectQuery("SELECT a.id, a.title").
		WithArgs(11).
		WillReturnError(errors.New("database error"))

	filter := repository.ListFilter{
		Limit: 10,
	}

	articles, err := repo.ListArticles(context.Background(), filter)

	require.Error(t, err)
	assert.Nil(t, articles)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetArticleByID(t *testing.T) {
	repo, mock, cleanup := setupArticleRepository(t)
	defer cleanup()

	articleID := uuid.New()
	authorID := uuid.New()
	now := time.Now()

	rows := sqlmock.NewRows([]string{
		"id",
		"author_id",
		"author_name",
		"title",
		"body",
		"created_at",
	}).
		AddRow(
			articleID,
			authorID,
			"Abimanyu",
			"Belajar Golang",
			"Artikel tentang Golang",
			now,
		)

	mock.ExpectQuery("SELECT a.id, a.author_id").
		WithArgs(articleID).
		WillReturnRows(rows)

	article, err := repo.GetArticleByID(
		context.Background(),
		articleID,
	)

	require.NoError(t, err)
	require.NotNil(t, article)

	assert.Equal(t, articleID, article.ID)
	assert.Equal(t, authorID, article.AuthorID)
	assert.Equal(t, "Abimanyu", article.AuthorName)
	assert.Equal(t, "Belajar Golang", article.Title)
	assert.Equal(t, "Artikel tentang Golang", article.Body)
	assert.Equal(t, now, article.CreatedAt)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetArticleByID_NotFound(t *testing.T) {
	repo, mock, cleanup := setupArticleRepository(t)
	defer cleanup()

	id := uuid.New()

	mock.ExpectQuery("SELECT a.id, a.author_id").
		WithArgs(id).
		WillReturnError(sql.ErrNoRows)

	article, err := repo.GetArticleByID(
		context.Background(),
		id,
	)

	require.Nil(t, article)
	require.ErrorIs(t, err, models.ErrArticleNotFound)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetArticleByID_DatabaseError(t *testing.T) {
	repo, mock, cleanup := setupArticleRepository(t)
	defer cleanup()

	id := uuid.New()

	mock.ExpectQuery("SELECT a.id, a.author_id").
		WithArgs(id).
		WillReturnError(errors.New("database error"))

	article, err := repo.GetArticleByID(
		context.Background(),
		id,
	)

	require.Nil(t, article)
	require.Error(t, err)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateArticleRequest(t *testing.T) {
	repo, mock, cleanup := setupArticleRepository(t)
	defer cleanup()

	article := &models.Articles{
		ID:    uuid.New(),
		Title: "Updated Title",
		Body:  "Updated Body",
	}

	authorID := uuid.New()
	now := time.Now()

	rows := sqlmock.NewRows([]string{
		"author_id",
		"created_at",
	}).
		AddRow(authorID, now)

	mock.ExpectQuery("UPDATE articles").
		WithArgs(
			article.Title,
			article.Body,
			article.ID,
		).
		WillReturnRows(rows)

	err := repo.UpdateArticleRequest(
		context.Background(),
		article,
	)

	require.NoError(t, err)

	assert.Equal(t, authorID, article.AuthorID)
	assert.Equal(t, now, article.CreatedAt)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateArticleRequest_NotFound(t *testing.T) {
	repo, mock, cleanup := setupArticleRepository(t)
	defer cleanup()

	article := &models.Articles{
		ID:    uuid.New(),
		Title: "Updated Title",
		Body:  "Updated Body",
	}

	mock.ExpectQuery("UPDATE articles").
		WithArgs(
			article.Title,
			article.Body,
			article.ID,
		).
		WillReturnError(sql.ErrNoRows)

	err := repo.UpdateArticleRequest(
		context.Background(),
		article,
	)

	require.ErrorIs(t, err, models.ErrArticleNotFound)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateArticleRequest_DatabaseError(t *testing.T) {
	repo, mock, cleanup := setupArticleRepository(t)
	defer cleanup()

	article := &models.Articles{
		ID:    uuid.New(),
		Title: "Updated Title",
		Body:  "Updated Body",
	}

	mock.ExpectQuery("UPDATE articles").
		WithArgs(
			article.Title,
			article.Body,
			article.ID,
		).
		WillReturnError(errors.New("database error"))

	err := repo.UpdateArticleRequest(
		context.Background(),
		article,
	)

	require.Error(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}
