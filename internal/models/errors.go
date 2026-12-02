package models

import "errors"

// Bantuan AI: mengumpulkan sentinel error agar service, handler, dan repository memakai nilai error yang sama.
var (
	ErrInvalidAuthorName = errors.New("invalid author name")
	ErrInvalidInput      = errors.New("invalid input")
	ErrAuthorNotFound    = errors.New("author not found")
	ErrArticleNotFound   = errors.New("article not found")
	ErrInvalidCursor     = errors.New("invalid cursor")
)
