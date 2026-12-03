CREATE TABLE book_author (
    book_id UUID NOT NULL,
    author_id UUID NOT NULL,
    
    CONSTRAINT pk_author_book
    PRIMARY KEY(book_id, author_id),

    CONSTRAINT fk_books
    FOREIGN KEY(book_id) 
    REFERENCES books(id),

    CONSTRAINT fk_authors
    FOREIGN KEY(author_id) 
    REFERENCES authors(id)
);