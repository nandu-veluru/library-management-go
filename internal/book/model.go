package book

import (
	"time"

	"github.com/HemanthGowda/library-management-go/internal/author"
)

type Book struct {
	ID              string
	Title           string
	AuthorID        string
	AuthorName      string
	ISBN            string
	Description     string
	PublicationYear int
	TotalCopies     int
	AvailableCopies int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type UpdateBookRequest struct {
	Title           *string `json:"title"`
	AuthorID        *string `json:"authorId"`
	AuthorName      *string `json:"authorName"`
	ISBN            *string `json:"isbn"`
	Description     *string `json:"description"`
	PublicationYear *int    `json:"publicationYear"`
	TotalCopies     *int    `json:"totalCopies"`
	AvailableCopies *int    `json:"availableCopies"`
}

type CreateBookRequest struct {
	Title           string `json:"title"`
	AuthorID        string `json:"authorId"`
	ISBN            string `json:"isbn"`
	Description     string `json:"description"`
	PublicationYear int    `json:"publicationYear"`
	TotalCopies     int    `json:"totalCopies"`
	AvailableCopies int    `json:"availableCopies"`
}

type BookResponse struct {
	ID              string                `json:"id"`
	Title           string                `json:"title"`
	AuthorID        string                `json:"authorId"`
	AuthorName      string                `json:"authorName"`
	ISBN            string                `json:"isbn"`
	Description     string                `json:"description"`
	PublicationYear int                   `json:"publicationYear"`
	TotalCopies     int                   `json:"totalCopies"`
	AvailableCopies int                   `json:"availableCopies"`
	CreatedAt       time.Time             `json:"createdAt"`
	UpdatedAt       time.Time             `json:"updatedAt"`
	Author          author.AuthorResponse `json:"author"`
}

type AuthorBooksResponse struct {
	AuthorID   string `json:"author_id"`
	AuthorName string `json:"author_name"`
	Books      []Book `json:"books"`
}
