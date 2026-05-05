package services

import (
	"fmt"
	"sync"
	"time"

	"example.com/internal/core/domain"
)

// Collection is a simple in-memory database of books
type Collection struct {
	sync.Mutex
	books  map[int]domain.Book
	nextId int
}

// NewBookCollection is a constructor to create new instance of collection
func NewBookCollection() *Collection {
	cl := &Collection{}
	cl.books = make(map[int]domain.Book)
	cl.nextId = 0
	return cl
}

// AddBook adds a new book in the collection
func (cl *Collection) AddBook(title string, author string, tags []string, status string, createdAt time.Time) int {
	cl.Lock()
	defer cl.Unlock()
	book := domain.Book{
		Id:        cl.nextId,
		Title:     title,
		Author:    author,
		Status:    status,
		CreatedAt: createdAt,
	}
	book.Tags = make([]string, len(tags))
	copy(book.Tags, tags)

	cl.books[cl.nextId] = book
	cl.nextId++
	return book.Id
}

// GetAllBooks return all books in a collection
func (cl *Collection) GetAllBooks() []domain.Book {
	cl.Lock()
	defer cl.Unlock()
	allBooks := make([]domain.Book, 0, len(cl.books))

	for _, book := range cl.books {
		allBooks = append(allBooks, book)
	}
	return allBooks
}

// GetBookbyTitle returns books in a collection by the given title
func (cl *Collection) GetBookbyTitle(title string) (*domain.Book, error) {
	cl.Lock()
	defer cl.Unlock()

	for _, book := range cl.books {
		if book.Title == title {
			return &book, nil
		}
	}
	return nil, fmt.Errorf("book with title=%v not found", title)
}

// GetBooksbyAuthor return all books in a collection by the given author
func (cl *Collection) GetBooksbyAuthor(author string) ([]domain.Book, error) {
	cl.Lock()
	defer cl.Unlock()
	allBooksbyAuthor := make([]domain.Book, 0, len(cl.books))
	for _, book := range cl.books {
		if book.Author == author {
			allBooksbyAuthor = append(allBooksbyAuthor, book)
		}
	}
	return allBooksbyAuthor, nil
}

// GetBooksbyTags returns all books in a collection with the provided tag
func (cl *Collection) GetBooksbyTags(tag string) []domain.Book {
	cl.Lock()
	defer cl.Unlock()

	books := make([]domain.Book, 0, len(cl.books))

bookloop:
	for _, book := range cl.books {
		for _, bookTag := range book.Tags {
			if bookTag == tag {
				books = append(books, book)
				continue bookloop
			}
		}
	}
	return books
}

// GetBooksbyStatus returns all books in a collection with the provided status
func (cl *Collection) GetBooksbyStatus(status string) []domain.Book {
	cl.Lock()
	defer cl.Unlock()
	books := make([]domain.Book, 0, len(cl.books))

	for _, book := range cl.books {
		if book.Status == status {
			books = append(books, book)
		}
	}
	return books

}

// RateBookbyTitile is used to rate a book in a collection
func (cl *Collection) RateBookbyTitle(title string, rating float32) bool {
	cl.Lock()
	defer cl.Unlock()
	for id, book := range cl.books {
		if book.Title == title {
			book.Rating = rating
			cl.books[id] = book
			return true
		}
	}
	return false
}

// DeleteBookbyTitle delets book by title and return an error if book not found
func (cl *Collection) DeleteBookbyTitle(title string) error {
	cl.Lock()
	defer cl.Unlock()

	for id, book := range cl.books {
		if book.Title == title {
			delete(cl.books, id)
			return nil
		}
	}
	return fmt.Errorf("Book with title %v not found", title)
}

// DeleteAllBooks delete all book and returns an error if book not found
func (cl *Collection) DeleteAllBooks() error {
	cl.Lock()
	defer cl.Unlock()

	cl.books = make(map[int]domain.Book)
	return nil
}

// AddNoteToBook add a note to a book in a collection
func (cl *Collection) AddNoteToBook(bookTitle string, noteTitle string, content string) error {
	cl.Lock()
	defer cl.Unlock()

bookloop:
	for _, book := range cl.books {
		if book.Title == bookTitle {
			book.AddNote(noteTitle, content, 0)
			break bookloop
		}
	}
	return nil
}

// getNotebyTitle returns a note with the provided title
func (cl *Collection) GetNotebyTitle(bookTitle string, noteTitle string) (*domain.Note, error) {
	cl.Lock()
	defer cl.Unlock()

	for _, book := range cl.books {
		if book.Title == bookTitle {
			for _, note := range book.Notes {
				if note.Title == noteTitle {
					return &note, nil
				}
			}
			return nil, fmt.Errorf("Book wiith title %v not found", bookTitle)
		}
	}
	return nil, fmt.Errorf("note with title %v note found", noteTitle)
}

// DeleteNoteByTitle deletes a specific note from a specific book
func (cl *Collection) DeleteNoteByTitle(bookTitle string, noteTitle string) error {
	cl.Lock()
	defer cl.Unlock()

	for id, book := range cl.books {
		if book.Title == bookTitle {
			book.DeleteNoteByTitle(noteTitle)
			cl.books[id] = book // CRITICAL: Save the modified book back to the map
			return nil
		}
	}
	return fmt.Errorf("book with title %s not found", bookTitle)
}

// DeleteAllNotesByBook removes all notes associated with a specific book
func (cl *Collection) DeleteAllNotesByBook(bookTitle string) error {
	cl.Lock()
	defer cl.Unlock()

	for id, book := range cl.books {
		if book.Title == bookTitle {
			book.DeleteAllNotes()
			cl.books[id] = book // Save the cleared slice back to the map
			return nil
		}
	}
	return fmt.Errorf("book with title %s not found", bookTitle)
}
