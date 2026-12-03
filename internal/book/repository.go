package book

import (
	"context"
	"errors"
	"github.com/HemanthGowda/library-management-go/internal/author"
)

var (
	ErrNotFound       = errors.New("book not found")
	ErrDuplicate      = errors.New("book already exists")
	ErrAuthorNotFound = errors.New("author not found")
)

type Repository interface {
	FindByID(ctx context.Context, id string) (Book, error)
	ISBNUsedByOther(ctx context.Context, isbn, id string) (bool, error)
	Update(ctx context.Context, book Book) (Book, error)
	ExistsByISBN(ctx context.Context, isbn string) (bool, error)
	Insert(ctx context.Context, book Book) (Book, error)
    AssignAuthor(ctx context.Context, bookID string, authorID string) error
	GetAuthor(ctx context.Context, bookID string) (author.AuthorResponse, error)
	FindBooksByAuthorID(ctx context.Context, authorID string) (AuthorBooksResponse, error)
}
