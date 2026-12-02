package dto

import (
	"github.com/google/uuid"
)

type AuthorBase struct {
	Name string `json:"name"`
}

type AuthorResponse struct {
	ID uuid.UUID `json:"id"`
	AuthorBase
}
