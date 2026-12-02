package testservice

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

	gotLimit  int
	gotOffset int
	gotID     uuid.UUID
}

func (f *mockAuthorRepository) CreateAuthor(ctx context.Context, a *models.Author) error {
	if f.err != nil {
		return f.err
	}
	f.saved = a
	return nil
}

func (f *mockAuthorRepository) ListAuthors(ctx context.Context, limit, offset int) ([]*models.Author, error) {
	f.gotLimit = limit
	f.gotOffset = offset

	if f.err != nil {
		return nil, f.err
	}
	return f.list, nil
}
func (f *mockAuthorRepository) GetAuthorByID(ctx context.Context, id uuid.UUID) (*models.Author, error) {
	f.gotID = id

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

func TestListAuthors(t *testing.T) {
	id1 := uuid.New()
	id2 := uuid.New()

	repo := &mockAuthorRepository{
		list: []*models.Author{
			{
				ID:   id1,
				Name: "Budi",
			},
			{
				ID:   id2,
				Name: "Andi",
			},
		},
	}

	s := service.NewAuthorServiceWithIDGen(
		repo,
		func() (uuid.UUID, error) {
			return uuid.New(), nil
		},
	)

	got, err := s.ListAuthors(context.Background(), 10, 0)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("expected 2 authors, got %d", len(got))
	}

	if got[0].ID != id1 || got[0].Name != "Budi" {
		t.Errorf("unexpected first author: %+v", got[0])
	}

	if got[1].ID != id2 || got[1].Name != "Andi" {
		t.Errorf("unexpected second author: %+v", got[1])
	}

	if repo.gotLimit != 10 {
		t.Errorf("limit = %d, want 10", repo.gotLimit)
	}

	if repo.gotOffset != 0 {
		t.Errorf("offset = %d, want 0", repo.gotOffset)
	}
}

func TestGetAuthorByID(t *testing.T) {
	id := uuid.New()

	repo := &mockAuthorRepository{
		get: &models.Author{
			ID:   id,
			Name: "Budi",
		},
	}

	s := service.NewAuthorServiceWithIDGen(
		repo,
		func() (uuid.UUID, error) {
			return uuid.New(), nil
		},
	)

	got, err := s.GetAuthorByID(context.Background(), id)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got == nil {
		t.Fatal("expected author, got nil")
	}

	if got.ID != id {
		t.Errorf("id = %s, want %s", got.ID, id)
	}

	if got.Name != "Budi" {
		t.Errorf("name = %q, want Budi", got.Name)
	}

	if repo.gotID != id {
		t.Errorf("repository received ID %s, want %s", repo.gotID, id)
	}
}
