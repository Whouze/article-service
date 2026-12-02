package models

import "errors"

var (
	ErrInvalidAuthorName = errors.New("invalid author name")
	ErrInvalidInput      = errors.New("invalid input")
	ErrAuthorNotFound    = errors.New("author not found")
	ErrArticleNotFound   = errors.New("article not found")
)
