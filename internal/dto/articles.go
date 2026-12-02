package dto

import (
	"time"

	"github.com/google/uuid"
)

type ArticleBase struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type CreateArticleRequest struct {
	AuthorID uuid.UUID `json:"author_id"`
	ArticleBase
}

type ArticleResponse struct {
	ID uuid.UUID `json:"id"`
	ArticleBase
	CreatedAt time.Time `json:"created_at"`
}

type UpdateArticleRequest struct {
	ArticleBase
}

type ArticleWithAuthorResponse struct {
	ID uuid.UUID `json:"id"`
	ArticleBase
	CreatedAt time.Time      `json:"created_at"`
	Author    AuthorResponse `json:"author"`
}

// saran dari AI untuk membuat dto untuk list articles (reques & response) agar bisa menampung response dari list articles
type ListArticlesRequest struct {
	AuthorName string `form:"author"`
	Query      string `form:"query"`
	Cursor     string `form:"cursor"` // opaque, di-decode di service
	Limit      int    `form:"limit"`
}

type ListArticlesResponse struct {
	Items      []ArticleWithAuthorResponse `json:"items"`
	NextCursor string                      `json:"next_cursor,omitempty"`
	HasMore    bool                        `json:"has_more"`
}
