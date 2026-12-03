package book

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/HemanthGowda/library-management-go/internal/author"
	"github.com/HemanthGowda/library-management-go/internal/domain"
	// "github.com/gofiber/fiber/v3/middleware/responsetime"
)

var isbnPattern = regexp.MustCompile(`^(97[89])?\d{9}[\dXx]$`)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) Update(ctx context.Context, bookID string, request UpdateBookRequest) (BookResponse, error) {
	if violations := validateUpdate(request); len(violations) > 0 {
		return BookResponse{}, domain.ValidationFailed(violations)
	}

	existing, err := s.repository.FindByID(ctx, bookID)
	if errors.Is(err, ErrNotFound) {
		return BookResponse{}, domain.NotFound("Book not found: " + bookID)
	}
	if err != nil {
		return BookResponse{}, err
	}

	isbn := normalizeISBN(*request.ISBN)
	taken, err := s.repository.ISBNUsedByOther(ctx, isbn, bookID)
	if err != nil {
		return BookResponse{}, err
	}
	if taken {
		return BookResponse{}, domain.Conflict("ISBN is already assigned to another book")
	}
	if *request.AvailableCopies > *request.TotalCopies {
		return BookResponse{}, domain.BadRequest("Available copies cannot exceed total copies")
	}

	existing.Title = strings.TrimSpace(*request.Title)
	existing.AuthorName = strings.TrimSpace(*request.AuthorName)
	existing.ISBN = isbn
	existing.Description = ""
	if request.Description != nil {
		existing.Description = strings.TrimSpace(*request.Description)
	}
	existing.PublicationYear = *request.PublicationYear
	existing.TotalCopies = *request.TotalCopies
	existing.AvailableCopies = *request.AvailableCopies

	updated, err := s.repository.Update(ctx, existing)
	if errors.Is(err, ErrNotFound) {
		return BookResponse{}, domain.NotFound("Book not found: " + bookID)
	}
	if errors.Is(err, ErrDuplicate) {
		return BookResponse{}, domain.Conflict("ISBN is already assigned to another book")
	}
	if err != nil {
		return BookResponse{}, err
	}
	return toResponse(updated), nil
}

func validateUpdate(request UpdateBookRequest) []domain.Violation {
	var violations []domain.Violation

	switch {
	case request.Title == nil || strings.TrimSpace(*request.Title) == "":
		violations = append(violations, domain.Violation{Field: "title", Message: "Title is required"})
	case utf8.RuneCountInString(strings.TrimSpace(*request.Title)) > 200:
		violations = append(violations, domain.Violation{Field: "title", Message: "Title must be between 1 and 200 characters"})
	}

	switch {
	case request.AuthorName == nil || strings.TrimSpace(*request.AuthorName) == "":
		violations = append(violations, domain.Violation{Field: "authorName", Message: "Author name is required"})
	case utf8.RuneCountInString(strings.TrimSpace(*request.AuthorName)) > 160:
		violations = append(violations, domain.Violation{Field: "authorName", Message: "Author name must be between 1 and 160 characters"})
	}

	switch {
	case request.ISBN == nil || strings.TrimSpace(*request.ISBN) == "":
		violations = append(violations, domain.Violation{Field: "isbn", Message: "ISBN is required"})
	case !isbnPattern.MatchString(strings.TrimSpace(*request.ISBN)):
		violations = append(violations, domain.Violation{Field: "isbn", Message: "ISBN must be a valid ISBN-10 or ISBN-13 without hyphens"})
	}

	if request.Description != nil && utf8.RuneCountInString(*request.Description) > 2000 {
		violations = append(violations, domain.Violation{Field: "description", Message: "Description must be at most 2000 characters"})
	}

	switch {
	case request.PublicationYear == nil:
		violations = append(violations, domain.Violation{Field: "publicationYear", Message: "Publication year is required"})
	case *request.PublicationYear < 1450:
		violations = append(violations, domain.Violation{Field: "publicationYear", Message: "Publication year must be 1450 or later"})
	case *request.PublicationYear > 2100:
		violations = append(violations, domain.Violation{Field: "publicationYear", Message: "Publication year must be 2100 or earlier"})
	}

	switch {
	case request.TotalCopies == nil:
		violations = append(violations, domain.Violation{Field: "totalCopies", Message: "Total copies is required"})
	case *request.TotalCopies < 1:
		violations = append(violations, domain.Violation{Field: "totalCopies", Message: "Total copies must be at least 1"})
	case *request.TotalCopies > 10000:
		violations = append(violations, domain.Violation{Field: "totalCopies", Message: "Total copies must be at most 10000"})
	}

	switch {
	case request.AvailableCopies == nil:
		violations = append(violations, domain.Violation{Field: "availableCopies", Message: "Available copies is required"})
	case *request.AvailableCopies < 0:
		violations = append(violations, domain.Violation{Field: "availableCopies", Message: "Available copies cannot be negative"})
	case *request.AvailableCopies > 10000:
		violations = append(violations, domain.Violation{Field: "availableCopies", Message: "Available copies must be at most 10000"})
	}

	return violations
}

func validateCreate(request CreateBookRequest) []domain.Violation {
	var violations []domain.Violation

	if strings.TrimSpace(request.Title) == "" {
		violations = append(violations, domain.Violation{
			Field: "title", Message: "Title is required",
		})
	} else if utf8.RuneCountInString(strings.TrimSpace(request.Title)) > 200 {
		violations = append(violations, domain.Violation{
			Field: "title", Message: "Title must be between 1 and 200 characters",
		})
	}

	if strings.TrimSpace(request.AuthorID) == "" {
		violations = append(violations, domain.Violation{
			Field: "authorId", Message: "Author is required",
		})
	}

	isbn := normalizeISBN(request.ISBN)
	if isbn == "" {
		violations = append(violations, domain.Violation{
			Field: "isbn", Message: "ISBN is required",
		})
	} else if !isbnPattern.MatchString(isbn) {
		violations = append(violations, domain.Violation{
			Field: "isbn", Message: "ISBN must be a valid ISBN-10 or ISBN-13 without hyphens",
		})
	}

	if utf8.RuneCountInString(request.Description) > 2000 {
		violations = append(violations, domain.Violation{
			Field: "description", Message: "Description must be at most 2000 characters",
		})
	}

	if request.PublicationYear < 1450 || request.PublicationYear > 2100 {
		violations = append(violations, domain.Violation{
			Field: "publicationYear", Message: "Publication year must be between 1450 and 2100",
		})
	}

	if request.TotalCopies < 1 || request.TotalCopies > 10000 {
		violations = append(violations, domain.Violation{
			Field: "totalCopies", Message: "Total copies must be between 1 and 10000",
		})
	}

	if request.AvailableCopies < 0 || request.AvailableCopies > 10000 {
		violations = append(violations, domain.Violation{
			Field: "availableCopies", Message: "Available copies must be between 0 and 10000",
		})
	}

	if request.AvailableCopies > request.TotalCopies {
		violations = append(violations, domain.Violation{
			Field: "availableCopies", Message: "Available copies cannot exceed total copies",
		})
	}

	return violations
}

func normalizeISBN(isbn string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(isbn), "-", ""))
}
func (s *Service) AssignAuthor(ctx context.Context, bookID string, authorID string) (author.AuthorResponse, error) {
	if strings.TrimSpace(bookID) == "" {
		return author.AuthorResponse{}, domain.BadRequest("Book ID is required")
	}

	if strings.TrimSpace(authorID) == "" {
		return author.AuthorResponse{}, domain.BadRequest("Author ID is required")
	}

	_, err := s.repository.FindByID(ctx, bookID)
	if errors.Is(err, ErrNotFound) {
		return author.AuthorResponse{}, domain.NotFound("Book not found")
	}
	if err != nil {
		return author.AuthorResponse{}, err
	}

	err = s.repository.AssignAuthor(ctx, bookID, authorID)
	if errors.Is(err, ErrAuthorNotFound) {
		return author.AuthorResponse{}, domain.NotFound("Author not found")
	}
	if err != nil {
		return author.AuthorResponse{}, err
	}

	return s.repository.GetAuthor(ctx, bookID)
}

func (s *Service) GetAuthor(ctx context.Context, bookID string) (author.AuthorResponse, error) {
	response, err := s.repository.GetAuthor(ctx, bookID)

	if errors.Is(err, ErrAuthorNotFound) {
		return author.AuthorResponse{}, domain.NotFound("Author not found for this book")
	}

	if err != nil {
		return author.AuthorResponse{}, err
	}

	return response, nil
}

func (s *Service) FindBooksByAuthorID(ctx context.Context, authorId string) (AuthorBooksResponse, error) {

	if authorId == "" {
		return AuthorBooksResponse{}, errors.New("author ID is required")
	}

	response, err := s.repository.FindBooksByAuthorID(ctx, authorId)

	if err != nil {
		return AuthorBooksResponse{}, err
	}

	return response, nil
}

func (s *Service) AddBook(ctx context.Context, request CreateBookRequest) (BookResponse, error) {

	if violations := validateCreate(request); len(violations) > 0 {
		return BookResponse{}, domain.ValidationFailed(violations)
	}

	authorDetails, err := s.repository.FindBooksByAuthorID(ctx, request.AuthorID)

	if errors.Is(err, ErrAuthorNotFound) {
		return BookResponse{}, domain.NotFound("Author not found")
	}

	if err != nil {
		return BookResponse{}, err
	}

	isbn := normalizeISBN(request.ISBN)

	exists, err := s.repository.ExistsByISBN(ctx, isbn)
	if err != nil {
		return BookResponse{}, err
	}

	if exists {
		return BookResponse{}, domain.Conflict("ISBN is already assigned to another book")
	}

	newBook := Book{
		Title:           strings.TrimSpace(request.Title),
		AuthorID:        request.AuthorID,
		AuthorName:      authorDetails.AuthorName,
		ISBN:            isbn,
		Description:     strings.TrimSpace(request.Description),
		PublicationYear: request.PublicationYear,
		TotalCopies:     request.TotalCopies,
		AvailableCopies: request.AvailableCopies,
	}

	inserted, err := s.repository.Insert(ctx, newBook)

	if errors.Is(err, ErrDuplicate) {
		return BookResponse{}, domain.Conflict("ISBN is already assigned to another book")
	}

	if err != nil {
		return BookResponse{}, err
	}

	err = s.repository.AssignAuthor(ctx, inserted.ID, request.AuthorID)

	if errors.Is(err, ErrAuthorNotFound) {
		return BookResponse{}, domain.NotFound("Author not found")
	}

	if err != nil {
		return BookResponse{}, err
	}

	authorResponse, err := s.repository.GetAuthor(ctx, inserted.ID)
	if err != nil {
		return BookResponse{}, err
	}

	response := toResponse(inserted)
	response.AuthorID = request.AuthorID
	response.AuthorName = authorResponse.Name
	response.Author = authorResponse

	return response, nil
}

func toResponse(book Book) BookResponse {
	return BookResponse{
		ID:              book.ID,
		Title:           book.Title,
		AuthorName:      book.AuthorName,
		ISBN:            book.ISBN,
		Description:     book.Description,
		PublicationYear: book.PublicationYear,
		TotalCopies:     book.TotalCopies,
		AvailableCopies: book.AvailableCopies,
		CreatedAt:       book.CreatedAt.UTC(),
		UpdatedAt:       book.UpdatedAt.UTC(),
	}
}
