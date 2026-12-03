package book

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/HemanthGowda/library-management-go/internal/author"
	"github.com/HemanthGowda/library-management-go/internal/db"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (Book, error) {
	if _, err := uuid.Parse(id); err != nil {
		return Book{}, ErrNotFound
	}

	row := r.pool.QueryRow(ctx, `
		SELECT
			b.id::text,
			b.title,
			COALESCE(a.name, b.author_name),
			b.isbn,
			b.description,
			b.publication_year,
			b.total_copies,
			b.available_copies,
			b.created_at,
			b.updated_at
		FROM books b
		LEFT JOIN book_author
		 ba ON ba.book_id = b.id
		LEFT JOIN authors a ON a.id = ba.author_id
		WHERE b.id = $1
	`, id)
	return scanBook(row)
}

func (r *PostgresRepository) ISBNUsedByOther(ctx context.Context, isbn, id string) (bool, error) {
	var used bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM books WHERE isbn = $1 AND id <> $2)
	`, isbn, id).Scan(&used)
	return used, err
}

func (r *PostgresRepository) Update(ctx context.Context, book Book) (Book, error) {
	row := r.pool.QueryRow(ctx, `
		UPDATE books
		SET title = $2,
		    author_name = $3,
		    isbn = $4,
		    description = $5,
		    publication_year = $6,
		    total_copies = $7,
		    available_copies = $8,
		    updated_at = now()
		WHERE id = $1
		RETURNING id::text, title, author_name, isbn, description, publication_year,
		          total_copies, available_copies, created_at, updated_at
	`, book.ID, book.Title, book.AuthorName, book.ISBN, nullable(book.Description),
		book.PublicationYear, book.TotalCopies, book.AvailableCopies)

	updated, err := scanBook(row)
	if errors.Is(err, ErrNotFound) {
		return Book{}, ErrNotFound
	}
	if db.IsUniqueViolation(err) {
		return Book{}, ErrDuplicate
	}
	return updated, err
}

func (r *PostgresRepository) ExistsByISBN(ctx context.Context, isbn string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM books WHERE isbn = $1)`, isbn).Scan(&exists)
	return exists, err
}

func (r *PostgresRepository) Insert(ctx context.Context, book Book) (Book, error) {
	if book.ID == "" {
		book.ID = uuid.NewString()
	}

	row := r.pool.QueryRow(ctx, `
		INSERT INTO books (
			id, title, author_name, isbn, description, publication_year, total_copies, available_copies
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id::text, title, author_name, isbn, description, publication_year,
		          total_copies, available_copies, created_at, updated_at
	`, book.ID, book.Title, book.AuthorName, book.ISBN, nullable(book.Description),
		book.PublicationYear, book.TotalCopies, book.AvailableCopies)

	inserted, err := scanBook(row)
	if db.IsUniqueViolation(err) {
		return Book{}, ErrDuplicate
	}
	return inserted, err
}

func (r *PostgresRepository) AssignAuthor(ctx context.Context, bookID string, authorID string) error {
	if _, err := uuid.Parse(bookID); err != nil {
		return ErrNotFound
	}

	if _, err := uuid.Parse(authorID); err != nil {
		return ErrAuthorNotFound
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var bookExists bool
	err = tx.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM books WHERE id = $1)`,
		bookID,
	).Scan(&bookExists)

	if err != nil {
		return err
	}
	if !bookExists {
		return ErrNotFound
	}

	var authorExists bool
	err = tx.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM authors WHERE id = $1)`,
		authorID,
	).Scan(&authorExists)

	if err != nil {
		return err
	}
	if !authorExists {
		return ErrAuthorNotFound
	}

	_, err = tx.Exec(ctx,
		`DELETE FROM book_author WHERE book_id = $1`,
		bookID,
	)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO book_author (book_id, author_id) VALUES ($1, $2)`,
		bookID,
		authorID,
	)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
func (r *PostgresRepository) GetAuthor(ctx context.Context, bookID string) (author.AuthorResponse, error) {
	if _, err := uuid.Parse(bookID); err != nil {
		return author.AuthorResponse{}, ErrNotFound
	}

	var a author.AuthorResponse

	err := r.pool.QueryRow(ctx, `
		SELECT
			a.id::text,
			a.name,
			a.biography,
			a.birth,
			a.nationality,
			a.created_at,
			a.updated_at
		FROM authors a
		JOIN book_author ba ON ba.author_id = a.id
		WHERE ba.book_id = $1
	`, bookID).Scan(
		&a.Id,
		&a.Name,
		&a.Biography,
		&a.Birth,
		&a.Nationality,
		&a.CreatedAt,
		&a.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return author.AuthorResponse{}, ErrAuthorNotFound
	}

	if err != nil {
		return author.AuthorResponse{}, err
	}

	return a, nil
}
func (r *PostgresRepository) FindBooksByAuthorID(ctx context.Context, authorID string) (AuthorBooksResponse, error) {
	var response AuthorBooksResponse

	if _, err := uuid.Parse(authorID); err != nil {
		return response, ErrAuthorNotFound
	}

	err := r.pool.QueryRow(ctx, `
		SELECT id::text, name
		FROM authors
		WHERE id = $1
	`, authorID).Scan(
		&response.AuthorID,
		&response.AuthorName,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return response, ErrAuthorNotFound
	}

	if err != nil {
		return response, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT b.id::text, b.title, b.isbn
		FROM books b
		JOIN book_author ba ON ba.book_id = b.id
		WHERE ba.author_id = $1
	`, authorID)

	if err != nil {
		return response, err
	}
	defer rows.Close()

	response.Books = []Book{}

	for rows.Next() {
		var book Book

		if err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.ISBN,
		); err != nil {
			return AuthorBooksResponse{}, err
		}

		response.Books = append(response.Books, book)
	}

	if err := rows.Err(); err != nil {
		return AuthorBooksResponse{}, err
	}

	return response, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanBook(row scanner) (Book, error) {
	var book Book
	var description *string
	err := row.Scan(
		&book.ID,
		&book.Title,
		&book.AuthorName,
		&book.ISBN,
		&description,
		&book.PublicationYear,
		&book.TotalCopies,
		&book.AvailableCopies,
		&book.CreatedAt,
		&book.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Book{}, ErrNotFound
	}
	if err != nil {
		return Book{}, err
	}
	if description != nil {
		book.Description = *description
	}
	book.CreatedAt = book.CreatedAt.UTC()
	book.UpdatedAt = book.UpdatedAt.UTC()
	return book, nil
}

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}
