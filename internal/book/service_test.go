package book

import (
	"context"
	"testing"
	"strings"

	"github.com/stretchr/testify/require"

	"github.com/HemanthGowda/library-management-go/internal/author"
	"github.com/HemanthGowda/library-management-go/internal/domain"
)

func TestUpdateReplacesMutableFields(t *testing.T) {
	repository := newFakeBookRepo()
	repository.books["book-1"] = Book{ID: "book-1", Title: "Old Title", ISBN: "9780134685991", TotalCopies: 2, AvailableCopies: 1}
	service := NewService(repository)

	response, err := service.Update(context.Background(), "book-1", UpdateBookRequest{
		Title:           str("New Title"),
		AuthorName:      str("New Author"),
		AuthorID:        str("author-1"),
		ISBN:            str("9780596009205"),
		Description:     str("Updated description"),
		PublicationYear: integer(2020),
		TotalCopies:     integer(5),
		AvailableCopies: integer(4),
	})
	require.NoError(t, err)
	require.Equal(t, "New Title", response.Title)
	require.Equal(t, "New Author", response.AuthorName)
	require.Equal(t, "9780596009205", response.ISBN)
	require.Equal(t, 5, response.TotalCopies)
	require.Equal(t, 4, response.AvailableCopies)
}

func TestUpdateFailsWhenBookMissing(t *testing.T) {
	service := NewService(newFakeBookRepo())
	_, err := service.Update(context.Background(), "missing", sampleRequest())
	var domainErr *domain.Error
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, domain.KindNotFound, domainErr.Kind)
}

func TestUpdateFailsWhenISBNConflicts(t *testing.T) {
	repository := newFakeBookRepo()
	repository.books["book-1"] = Book{ID: "book-1", ISBN: "9780134685991"}
	repository.books["book-2"] = Book{ID: "book-2", ISBN: "9780596009205"}
	service := NewService(repository)

	_, err := service.Update(context.Background(), "book-1", sampleRequest())
	var domainErr *domain.Error
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, domain.KindConflict, domainErr.Kind)
	require.Contains(t, domainErr.Message, "ISBN")
}

func TestUpdateFailsWhenAvailableExceedsTotal(t *testing.T) {
	repository := newFakeBookRepo()
	repository.books["book-1"] = Book{ID: "book-1", ISBN: "9780134685991"}
	service := NewService(repository)

	_, err := service.Update(context.Background(), "book-1", UpdateBookRequest{
		Title:           str("Title"),
		AuthorName:      str("Author"),
		AuthorID:        str("author-1"),
		ISBN:            str("9780596009205"),
		Description:     str("Desc"),
		PublicationYear: integer(2020),
		TotalCopies:     integer(2),
		AvailableCopies: integer(3),
	})
	var domainErr *domain.Error
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, domain.KindBadRequest, domainErr.Kind)
	require.Contains(t, domainErr.Message, "Available copies")
}

func TestAddBookSuccessfully(t *testing.T) {
	repository := newFakeBookRepo()

	repository.authors["author-1"] = author.AuthorResponse{
		Id:   "author-1",
		Name: "Paulo Coelho",
	}

	service := NewService(repository)

	response, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Alchemist",
		AuthorID:        "author-1",
		ISBN:            "9780062315007",
		Description:     "A story about following dreams",
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 10,
	})

	require.NoError(t, err)
	require.Equal(t, "The Alchemist", response.Title)
	require.Equal(t, "Paulo Coelho", response.AuthorName)
	require.Equal(t, "author-1", response.AuthorID)
	require.Equal(t, 10, response.TotalCopies)
}

func TestAddBookFailsWhenAuthorMissing(t *testing.T) {
	repository := newFakeBookRepo()
	service := NewService(repository)

	_, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Alchemist",
		AuthorID:        "missing-author",
		ISBN:            "9780062315007",
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 10,
	})

	require.Error(t, err)
}

func TestAddBookFailsWhenISBNExists(t *testing.T) {
	repository := newFakeBookRepo()

	repository.authors["author-1"] = author.AuthorResponse{
		Id:   "author-1",
		Name: "Paulo Coelho",
	}

	repository.books["book-1"] = Book{
		ID:   "book-1",
		ISBN: "9780062315007",
	}

	service := NewService(repository)

	_, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Alchemist",
		AuthorID:        "author-1",
		ISBN:            "9780062315007",
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 10,
	})

	var domainErr *domain.Error
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, domain.KindConflict, domainErr.Kind)
}

func TestAddBookFailsWhenTitleEmpty(t *testing.T) {
	service := NewService(newFakeBookRepo())

	_, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "",
		AuthorID:        "author-1",
		ISBN:            "9780062315007",
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 10,
	})

	require.Error(t, err)
}

func TestAddBookFailsWhenISBNInvalid(t *testing.T) {
	service := NewService(newFakeBookRepo())

	_, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Alchemist",
		AuthorID:        "author-1",
		ISBN:            "12345",
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 10,
	})

	require.Error(t, err)
}

func TestAddBookFailsWhenYearInvalid(t *testing.T) {
	service := NewService(newFakeBookRepo())

	_, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Alchemist",
		AuthorID:        "author-1",
		ISBN:            "9780062315007",
		PublicationYear: 1200,
		TotalCopies:     10,
		AvailableCopies: 10,
	})

	require.Error(t, err)
}

func TestAddBookFailsWhenAvailableExceedsTotal(t *testing.T) {
	service := NewService(newFakeBookRepo())

	_, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Alchemist",
		AuthorID:        "author-1",
		ISBN:            "9780062315007",
		PublicationYear: 1988,
		TotalCopies:     5,
		AvailableCopies: 8,
	})

	require.Error(t, err)
}

func TestAddBookFailsWhenDescriptionTooLong(t *testing.T) {
	service := NewService(newFakeBookRepo())

	_, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Alchemist",
		AuthorID:        "author-1",
		ISBN:            "9780062315007",
		Description:     strings.Repeat("a", 2001),
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 10,
	})

	require.Error(t, err)
}
func sampleRequest() UpdateBookRequest {
	return UpdateBookRequest{
		Title:           str("Title"),
		AuthorName:      str("Author"),
		AuthorID:        str("author-1"),
		ISBN:            str("9780596009205"),
		Description:     str("Desc"),
		PublicationYear: integer(2020),
		TotalCopies:     integer(5),
		AvailableCopies: integer(4),
	}
}

func str(value string) *string { return &value }
func integer(value int) *int   { return &value }

type fakeBookRepo struct {
	books   map[string]Book
	authors map[string]author.AuthorResponse
}

func newFakeBookRepo() *fakeBookRepo {
	return &fakeBookRepo{
		books:   map[string]Book{},
		authors: map[string]author.AuthorResponse{},
	}

}

func (f *fakeBookRepo) FindByID(_ context.Context, id string) (Book, error) {
	book, ok := f.books[id]
	if !ok {
		return Book{}, ErrNotFound
	}
	return book, nil
}

func (f *fakeBookRepo) ISBNUsedByOther(_ context.Context, isbn, id string) (bool, error) {
	for _, book := range f.books {
		if book.ISBN == isbn && book.ID != id {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeBookRepo) Update(_ context.Context, book Book) (Book, error) {
	if _, ok := f.books[book.ID]; !ok {
		return Book{}, ErrNotFound
	}
	f.books[book.ID] = book
	return book, nil
}

func (f *fakeBookRepo) ExistsByISBN(_ context.Context, isbn string) (bool, error) {
	for _, book := range f.books {
		if book.ISBN == isbn {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeBookRepo) Insert(_ context.Context, book Book) (Book, error) {
	f.books[book.ID] = book
	return book, nil
}

func (f *fakeBookRepo) AssignAuthor(_ context.Context, bookID, authorID string) error {
	book, ok := f.books[bookID]
	if !ok {
		return ErrNotFound
	}

	a, ok := f.authors[authorID]
	if !ok {
		return ErrAuthorNotFound
	}

	book.AuthorID = authorID
	book.AuthorName = a.Name
	f.books[bookID] = book

	return nil
}

func (f *fakeBookRepo) GetAuthor(_ context.Context, bookID string) (author.AuthorResponse, error) {
	book, ok := f.books[bookID]
	if !ok {
		return author.AuthorResponse{}, ErrNotFound
	}

	a, ok := f.authors[book.AuthorID]
	if !ok {
		return author.AuthorResponse{}, ErrAuthorNotFound
	}

	return a, nil
}
func (f *fakeBookRepo) FindBooksByAuthorID(_ context.Context, authorID string) (AuthorBooksResponse, error) {
	a, ok := f.authors[authorID]
	if !ok {
		return AuthorBooksResponse{}, ErrAuthorNotFound
	}

	response := AuthorBooksResponse{
		AuthorID:   a.Id,
		AuthorName: a.Name,
		Books:      []Book{},
	}

	for _, book := range f.books {
		if book.AuthorID == authorID {
			response.Books = append(response.Books, book)
		}
	}

	return response, nil
}
