package domain

import "time"

type Book struct {
	Id     int      `json:"id"`
	Title  string   `json:"title"`
	Author string   `json:"author"`
	Rating float32  `json:"rating"`
	Tags   []string `json:"tags,omitempty"`
	Status string   `json:"status"`
	// A slice of Notes allows one book to have multiple notes.
	Notes     []Note    `json:"notes,omitempty"`
	CreatedAt time.Time `json:"createdat"`
}

type Note struct {
	ID        int       `json:"id"`
	BookID    int       `json:"book_id"` // forign key
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	PageNum   int       `json:"page_num"`
	CreatedAt time.Time `json:"created_at"`
}

// AddNote adds note to a specific book
func (b *Book) AddNote(title string, content string, page int) {
	newNote := Note{
		ID:        len(b.Notes) + 1, // Simple ID generation for local testing
		BookID:    b.Id,             // Linking the "Foreign Key"
		Title:     title,
		Content:   content,
		PageNum:   page,
		CreatedAt: time.Now(),
	}
	b.Notes = append(b.Notes, newNote)
}

// DeleteNoteByTitle removes a note from the book's slice by its title
func (b *Book) DeleteNoteByTitle(title string) {
	for i, note := range b.Notes {
		if note.Title == title {
			// Remove the element at index i
			b.Notes = append(b.Notes[:i], b.Notes[i+1:]...)
			return
		}
	}
}

// DeleteAllNotes clears the notes slice for the book
func (b *Book) DeleteAllNotes() {
	b.Notes = []Note{}
}
