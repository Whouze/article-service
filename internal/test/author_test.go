package service

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"article-service/internal/dto"
	"article-service/internal/models"
	"article-service/internal/service"
)

type mockAuthorRepository struct {
	saved *models.Author
	err   error
	list  []*models.Author
	get   *models.Author
}

func (f *mockAuthorRepository) CreateAuthor(ctx context.Context, a *models.Author) error {
	if f.err != nil {
		return f.err
	}
	f.saved = a
	return nil
}

func (f *mockAuthorRepository) ListAuthors(ctx context.Context, limit, offset int) ([]*models.Author, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.list, nil
}
func (f *mockAuthorRepository) GetAuthorByID(ctx context.Context, id uuid.UUID) (*models.Author, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.get, nil
}

func TestCreateAuthor(t *testing.T) {
	fixedID := uuid.MustParse("11111111-1111-1111-1111-111111111111")

	repo := &mockAuthorRepository{}
	s := service.NewAuthorServiceWithIDGen(repo, func() (uuid.UUID, error) { return fixedID, nil })

	got, err := s.CreateAuthor(context.Background(), dto.AuthorBase{Name: "Budi"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.ID != fixedID {
		t.Fatalf("id = %s, want %s", got.ID, fixedID)
	}
	if got.Name != "Budi" {
		t.Fatalf("name = %q, want Budi", got.Name)
	}
	if repo.saved == nil || repo.saved.Name != "Budi" {
		t.Fatalf("repo tidak menerima data yang benar: %+v", repo.saved)
	}
}
