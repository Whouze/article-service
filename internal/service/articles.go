package service

import (
	"article-service/internal/dto"
	"article-service/internal/models"
	"article-service/internal/repository"
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
)

type ArticleRepository interface {
	CreateArticle(ctx context.Context, article *models.Articles) error
	listArticles(ctx context.Context, f repository.ListFilter) ([]repository.ArticleRow, error)
	UpdateArticleRequest(ctx context.Context, article *models.Articles) error
}

type ArticleService struct {
	repo  ArticleRepository
	newID func() (uuid.UUID, error)
}

func NewArticleService(repo ArticleRepository) *ArticleService {
	return &ArticleService{repo: repo, newID: uuid.NewV7}
}

func NewArticleServiceWithIDGen(repo ArticleRepository, newID func() (uuid.UUID, error)) *ArticleService {
	return &ArticleService{repo: repo, newID: newID}
}

var (
	ErrInvalidInput = errors.New("invalid input")
)

func (s *ArticleService) CreateArticle(ctx context.Context, req dto.CreateArticleRequest) (*dto.ArticleResponse, error) {
	authorID := req.AuthorID
	if authorID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	title := strings.TrimSpace(req.Title)
	body := strings.TrimSpace(req.Body)
	if title == "" || body == "" {
		return nil, ErrInvalidInput
	}

	id, err := s.newID()
	if err != nil {
		return nil, errors.New("failed to generate article ID")
	}
	article := models.Articles{
		ID:       id,
		AuthorID: authorID,
		Title:    title,
		Body:     body,
	}

	err = s.repo.CreateArticle(ctx, &article)
	if err != nil {
		return nil, errors.New("failed to create article")
	}

	res := &dto.ArticleResponse{
		ID:          article.ID,
		ArticleBase: dto.ArticleBase{Title: article.Title, Body: article.Body},
		CreatedAt:   article.CreatedAt,
	}
	return res, nil
}

func (s *ArticleService) listArticles(ctx context.Context, req dto.ListArticlesRequest) (*dto.ListArticlesResponse, error) {
	// Implementasi untuk memanggil repository dan mengembalikan hasilnya
	limit := req.Limit
	if limit <= 0 {
		limit = 10 // default limit
	}
	if limit > 100 {
		limit = 100
	}

	//ini dari AI untuk melakukan decode pada cursor yang akan dikirimkan
	var cur *repository.Cursor
	if req.Cursor != "" {
		c, err := decodeCursor(req.Cursor)
		if err != nil {
			return nil, ErrInvalidInput // 400
		}
		cur = c
	}

	rows, err := s.repo.listArticles(ctx, repository.ListFilter{
		AuthorName: strings.TrimSpace(req.AuthorName),
		Query:      strings.TrimSpace(req.Query),
		Cursor:     cur,
		Limit:      limit,
	})
	if err != nil {
		return nil, err
	}

	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}

	item := make([]dto.ArticleWithAuthorResponse, 0, len(rows))
	for _, r := range rows {
		item = append(item, dto.ArticleWithAuthorResponse{
			ID: r.AuthorID,
			ArticleBase: dto.ArticleBase{
				Title: r.Title,
				Body:  r.Body,
			},
			CreatedAt: r.CreatedAt,
			Author: dto.AuthorResponse{
				ID: r.AuthorID,
				AuthorBase: dto.AuthorBase{
					Name: r.AuthorName,
				},
			},
		})
	}

	resp := &dto.ListArticlesResponse{Items: item, HasMore: hasMore}

	if hasMore && len(rows) > 0 {
		last := rows[len(rows)-1]
		resp.NextCursor = encodeCursor(repository.Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}

	return resp, nil
}

func (s *ArticleService) UpdateArticle(ctx context.Context, id uuid.UUID, req dto.UpdateArticleRequest) (*dto.ArticleResponse, error) {
	if id == uuid.Nil {
		return nil, ErrInvalidInput
	}

	title := strings.TrimSpace(req.Title)
	body := strings.TrimSpace(req.Body)
	if title == "" || body == "" {
		return nil, ErrInvalidInput
	}

	article := &models.Articles{
		ID:    id,
		Title: title,
		Body:  body,
	}

	err := s.repo.UpdateArticleRequest(ctx, article)
	if err != nil {
		return nil, err
	}

	res := &dto.ArticleResponse{
		ID: article.ID,
		ArticleBase: dto.ArticleBase{
			Title: article.Title,
			Body:  article.Body,
		},
		CreatedAt: article.CreatedAt,
	}

	return res, nil

}
