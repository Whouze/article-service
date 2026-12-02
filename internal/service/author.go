package service

import (
	"article-service/internal/dto"
	"article-service/internal/models"
	"context"
	"errors"

	"github.com/google/uuid"
)

type AuthorRepository interface {
	CreateAuthor(ctx context.Context, author *models.Author) error
	ListAuthors(ctx context.Context, limit int, offset int) ([]*models.Author, error)
	GetAuthorByID(ctx context.Context, id uuid.UUID) (*models.Author, error)
}

type AuthorService struct {
	repo  AuthorRepository
	newID func() (uuid.UUID, error)
}

func NewAuthorService(repo AuthorRepository) *AuthorService {
	return &AuthorService{repo: repo, newID: uuid.NewV7}
}

// ini untuk test yang dibuat oleh AI, agar bisa di mock ID nya
func NewAuthorServiceWithIDGen(repo AuthorRepository, newID func() (uuid.UUID, error)) *AuthorService {
	return &AuthorService{repo: repo, newID: newID}
}

var (
	ErrInvalidAuthorName = errors.New("invalid author name")
)

func (s *AuthorService) CreateAuthor(ctx context.Context, req dto.AuthorBase) (*dto.AuthorResponse, error) {
	name := req.Name
	if name == "" {
		return nil, ErrInvalidAuthorName
	}

	id, err := s.newID()
	if err != nil {
		return nil, err
	}

	author := &models.Author{
		ID:   id,
		Name: name,
	}
	err = s.repo.CreateAuthor(ctx, author)
	if err != nil {
		return nil, err
	}
	res := &dto.AuthorResponse{
		ID:         author.ID,
		AuthorBase: dto.AuthorBase{Name: author.Name},
	}
	return res, nil
}

func (s *AuthorService) ListAuthors(ctx context.Context, limit int, offset int) ([]dto.AuthorResponse, error) {
	authors := make([]dto.AuthorResponse, 0)
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	authorsModel, err := s.repo.ListAuthors(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	for _, author := range authorsModel {
		authors = append(authors, dto.AuthorResponse{
			ID:         author.ID,
			AuthorBase: dto.AuthorBase{Name: author.Name},
		})
	}

	return authors, nil

}

func (s *AuthorService) GetAuthorByID(ctx context.Context, id uuid.UUID) (*dto.AuthorResponse, error) {
	author, err := s.repo.GetAuthorByID(ctx, id)
	if err != nil {
		return nil, err
	}

	res := &dto.AuthorResponse{
		ID:         author.ID,
		AuthorBase: dto.AuthorBase{Name: author.Name},
	}
	return res, nil
}
