package testservice

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"article-service/internal/dto"
	"article-service/internal/models"
	"article-service/internal/repository"
	"article-service/internal/service"
)

type mockArticleRepository struct {
	createdArticle *models.Articles
	updatedArticle *models.Articles
	articles       []repository.ArticleRow
	article        *repository.ArticleRow
}

func (m *mockArticleRepository) CreateArticle(
	ctx context.Context,
	article *models.Articles,
) error {
	m.createdArticle = article
	return nil
}

func (m *mockArticleRepository) ListArticles(
	ctx context.Context,
	f repository.ListFilter,
) ([]repository.ArticleRow, error) {
	return m.articles, nil
}

func (m *mockArticleRepository) GetArticleByID(
	ctx context.Context,
	id uuid.UUID,
) (*repository.ArticleRow, error) {
	return m.article, nil
}

func (m *mockArticleRepository) UpdateArticleRequest(
	ctx context.Context,
	article *models.Articles,
) error {
	m.updatedArticle = article
	return nil
}

func TestCreateArticle(t *testing.T) {
	articleID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	authorID := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	repo := &mockArticleRepository{}

	s := service.NewArticleServiceWithIDGen(
		repo,
		func() (uuid.UUID, error) {
			return articleID, nil
		},
	)

	req := dto.CreateArticleRequest{
		AuthorID: authorID,
		ArticleBase: dto.ArticleBase{
			Title: "  Belajar Go  ",
			Body:  "  Belajar membuat REST API dengan Go  ",
		},
	}

	got, err := s.CreateArticle(context.Background(), req)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if got.ID != articleID {
		t.Errorf("expected ID %v, got %v", articleID, got.ID)
	}

	if got.Title != "Belajar Go" {
		t.Errorf("expected title 'Belajar Go', got %q", got.Title)
	}

	if got.Body != "Belajar membuat REST API dengan Go" {
		t.Errorf("unexpected body: %q", got.Body)
	}

	if repo.createdArticle == nil {
		t.Fatal("expected article to be saved")
	}

	if repo.createdArticle.AuthorID != authorID {
		t.Errorf("expected author ID %v, got %v", authorID, repo.createdArticle.AuthorID)
	}
}

func TestListArticles(t *testing.T) {
	articleID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	authorID := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	now := time.Now()

	repo := &mockArticleRepository{
		articles: []repository.ArticleRow{
			{
				ID:         articleID,
				AuthorID:   authorID,
				AuthorName: "Budi",
				Title:      "Belajar Go",
				Body:       "Pengenalan bahasa Go",
				CreatedAt:  now,
			},
		},
	}

	s := service.NewArticleServiceWithIDGen(repo, nil)

	req := dto.ListArticlesRequest{
		Limit: 10,
	}

	got, err := s.ListArticles(context.Background(), req)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if len(got.Items) != 1 {
		t.Fatalf("expected 1 article, got %d", len(got.Items))
	}

	item := got.Items[0]

	if item.ID != articleID {
		t.Errorf("expected article ID %v, got %v", articleID, item.ID)
	}

	if item.Title != "Belajar Go" {
		t.Errorf("expected title 'Belajar Go', got %q", item.Title)
	}

	if item.Author.ID != authorID {
		t.Errorf("expected author ID %v, got %v", authorID, item.Author.ID)
	}

	if item.Author.Name != "Budi" {
		t.Errorf("expected author name 'Budi', got %q", item.Author.Name)
	}

	if got.HasMore {
		t.Error("expected HasMore to be false")
	}
}

func TestGetArticleByID(t *testing.T) {
	articleID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	authorID := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	now := time.Now()

	repo := &mockArticleRepository{
		article: &repository.ArticleRow{
			ID:         articleID,
			AuthorID:   authorID,
			AuthorName: "Budi",
			Title:      "Belajar Go",
			Body:       "Pengenalan bahasa Go",
			CreatedAt:  now,
		},
	}

	s := service.NewArticleServiceWithIDGen(repo, nil)

	got, err := s.GetArticleByID(context.Background(), articleID)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if got.ID != articleID {
		t.Errorf("expected article ID %v, got %v", articleID, got.ID)
	}

	if got.Title != "Belajar Go" {
		t.Errorf("expected title 'Belajar Go', got %q", got.Title)
	}

	if got.Body != "Pengenalan bahasa Go" {
		t.Errorf("unexpected body: %q", got.Body)
	}

	if got.Author.ID != authorID {
		t.Errorf("expected author ID %v, got %v", authorID, got.Author.ID)
	}

	if got.Author.Name != "Budi" {
		t.Errorf("expected author name 'Budi', got %q", got.Author.Name)
	}
}

func TestUpdateArticle(t *testing.T) {
	articleID := uuid.MustParse("11111111-1111-1111-1111-111111111111")

	repo := &mockArticleRepository{}

	s := service.NewArticleServiceWithIDGen(repo, nil)

	req := dto.UpdateArticleRequest{
		ArticleBase: dto.ArticleBase{
			Title: "  Belajar Go  ",
			Body:  "  Belajar membuat REST API dengan Go  ",
		},
	}

	got, err := s.UpdateArticle(context.Background(), articleID, req)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if got.ID != articleID {
		t.Errorf("expected article ID %v, got %v", articleID, got.ID)
	}

	if got.Title != "Belajar Go" {
		t.Errorf("expected title 'Belajar Go', got %q", got.Title)
	}

	if got.Body != "Belajar membuat REST API dengan Go" {
		t.Errorf("unexpected body: %q", got.Body)
	}

	if repo.updatedArticle == nil {
		t.Fatal("expected article to be updated")
	}

	if repo.updatedArticle.ID != articleID {
		t.Errorf("expected updated article ID %v, got %v", articleID, repo.updatedArticle.ID)
	}
}
