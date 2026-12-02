package repository_test

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	// Sesuaikan dengan module path project kamu.
	"article-service/internal/models"
	"article-service/internal/repository"
)

func setupAuthorRepository(t *testing.T) (
	*repository.AuthorRepository,
	sqlmock.Sqlmock,
	func(),
) {
	t.Helper()

	db, mock, err := sqlmock.New()
	require.NoError(t, err)

	repo := repository.NewAuthorRepository(db)

	cleanup := func() {
		db.Close()
	}

	return repo, mock, cleanup
}

func TestCreateAuthor(t *testing.T) {
	repo, mock, cleanup := setupAuthorRepository(t)
	defer cleanup()

	author := &models.Author{
		ID:   uuid.New(),
		Name: "Abimanyu",
	}

	mock.ExpectExec(regexp.QuoteMeta(
		"INSERT INTO authors (id, name) VALUES ($1, $2)",
	)).
		WithArgs(author.ID, author.Name).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := repo.CreateAuthor(context.Background(), author)

	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestCreateAuthor_Error(t *testing.T) {
	repo, mock, cleanup := setupAuthorRepository(t)
	defer cleanup()

	author := &models.Author{
		ID:   uuid.New(),
		Name: "Abimanyu",
	}

	mock.ExpectExec(regexp.QuoteMeta(
		"INSERT INTO authors (id, name) VALUES ($1, $2)",
	)).
		WithArgs(author.ID, author.Name).
		WillReturnError(errors.New("database error"))

	err := repo.CreateAuthor(context.Background(), author)

	require.Error(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestListAuthors(t *testing.T) {
	repo, mock, cleanup := setupAuthorRepository(t)
	defer cleanup()

	id1 := uuid.New()
	id2 := uuid.New()

	rows := sqlmock.NewRows([]string{"id", "name"}).
		AddRow(id1, "Abimanyu").
		AddRow(id2, "Budi")

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT id, name FROM authors LIMIT $1 OFFSET $2",
	)).
		WithArgs(10, 0).
		WillReturnRows(rows)

	authors, err := repo.ListAuthors(context.Background(), 10, 0)

	require.NoError(t, err)
	require.Len(t, authors, 2)

	assert.Equal(t, id1, authors[0].ID)
	assert.Equal(t, "Abimanyu", authors[0].Name)

	assert.Equal(t, id2, authors[1].ID)
	assert.Equal(t, "Budi", authors[1].Name)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestListAuthors_Empty(t *testing.T) {
	repo, mock, cleanup := setupAuthorRepository(t)
	defer cleanup()

	rows := sqlmock.NewRows([]string{"id", "name"})

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT id, name FROM authors LIMIT $1 OFFSET $2",
	)).
		WithArgs(10, 0).
		WillReturnRows(rows)

	authors, err := repo.ListAuthors(context.Background(), 10, 0)

	require.NoError(t, err)
	assert.Empty(t, authors)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestListAuthors_QueryError(t *testing.T) {
	repo, mock, cleanup := setupAuthorRepository(t)
	defer cleanup()

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT id, name FROM authors LIMIT $1 OFFSET $2",
	)).
		WithArgs(10, 0).
		WillReturnError(errors.New("database error"))

	authors, err := repo.ListAuthors(context.Background(), 10, 0)

	require.Error(t, err)
	assert.Nil(t, authors)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetAuthorByID(t *testing.T) {
	repo, mock, cleanup := setupAuthorRepository(t)
	defer cleanup()

	id := uuid.New()

	rows := sqlmock.NewRows([]string{"id", "name"}).
		AddRow(id, "Abimanyu")

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT id, name FROM authors WHERE id = $1",
	)).
		WithArgs(id).
		WillReturnRows(rows)

	author, err := repo.GetAuthorByID(context.Background(), id)

	require.NoError(t, err)
	require.NotNil(t, author)

	assert.Equal(t, id, author.ID)
	assert.Equal(t, "Abimanyu", author.Name)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetAuthorByID_NotFound(t *testing.T) {
	repo, mock, cleanup := setupAuthorRepository(t)
	defer cleanup()

	id := uuid.New()

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT id, name FROM authors WHERE id = $1",
	)).
		WithArgs(id).
		WillReturnError(sql.ErrNoRows)

	author, err := repo.GetAuthorByID(context.Background(), id)

	require.Nil(t, author)
	require.ErrorIs(t, err, models.ErrAuthorNotFound)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetAuthorByID_QueryError(t *testing.T) {
	repo, mock, cleanup := setupAuthorRepository(t)
	defer cleanup()

	id := uuid.New()

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT id, name FROM authors WHERE id = $1",
	)).
		WithArgs(id).
		WillReturnError(errors.New("database error"))

	author, err := repo.GetAuthorByID(context.Background(), id)

	require.Nil(t, author)
	require.Error(t, err)

	assert.NoError(t, mock.ExpectationsWereMet())
}
