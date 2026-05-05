package handlers

import (
	"encoding/json"
	"log"
	"mime"
	"net/http"
	"time"

	"example.com/internal/services"
)

// Dependancy injection
type bookServer struct {
	collection *services.Collection
}

func NewBookServer() *bookServer {
	collection := services.NewBookCollection()
	return &bookServer{collection: collection}
}

// rendersJson renders 'v' as JSON and writes is as a response into w
func renderJson(w http.ResponseWriter, v interface{}) {
	if v == nil {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("{}")) // Send an empty JSON object
		return
	}

	js, err := json.Marshal(v)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(js)
}

func (bs *bookServer) AddBookHandler(w http.ResponseWriter, req *http.Request) {
	log.Printf("handling add book at %s\n", req.URL.Path)

	type RequestBook struct {
		Title     string    `json:"title"`
		Author    string    `json:"author"`
		Tags      []string  `json:"tags"`
		Status    string    `json:"status"`
		CreatedAt time.Time `json:"createdat"`
	}

	type ResponseId struct {
		Id int `json:"id"`
	}

	contentType := req.Header.Get("Content-Type")
	mediatype, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if mediatype != "application/json" {
		http.Error(w, "expect application/json Content-Type", http.StatusUnsupportedMediaType)
		return
	}

	dec := json.NewDecoder(req.Body)
	dec.DisallowUnknownFields()

	var rb RequestBook
	if err := dec.Decode(&rb); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	id := bs.collection.AddBook(rb.Title, rb.Author, rb.Tags, rb.Status, rb.CreatedAt)
	renderJson(w, ResponseId{Id: id})
}

func (bs *bookServer) GetAllBooksHandler(w http.ResponseWriter, req *http.Request) {
	log.Printf("handling get all books at %s", req.URL.Path)
	allBooks := bs.collection.GetAllBooks()
	renderJson(w, allBooks)
}

func (bs *bookServer) GetBookbyTitleHandler(w http.ResponseWriter, req *http.Request) {
	log.Printf("handling get book by title at %s'n", req.URL.Path)

	title := req.PathValue("title")
	book, err := bs.collection.GetBookbyTitle(title)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	renderJson(w, book)
}

func (bs *bookServer) GetBooksbyAuthorHandler(w http.ResponseWriter, req *http.Request) {
	log.Printf("handling get book by author at %s \n", req.URL.Path)

	author := req.PathValue("author")
	book, err := bs.collection.GetBooksbyAuthor(author)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	renderJson(w, book)
}

func (bs *bookServer) GetBooksbyTagsHandler(w http.ResponseWriter, req *http.Request) {
	log.Printf("handling get book by tags at %s\n", req.URL.Path)

	tags := req.PathValue("tags")
	books := bs.collection.GetBooksbyTags(tags)
	renderJson(w, books)
}

func (bs *bookServer) GetBooksbyStatusHandler(w http.ResponseWriter, req *http.Request) {
	log.Printf("handling get book by status at %s\n", req.URL.Path)

	status := req.PathValue("status")
	books := bs.collection.GetBooksbyStatus(status)
	renderJson(w, books)
}

func (bs *bookServer) RateBookbyTitleHandler(w http.ResponseWriter, req *http.Request) {
	title := req.PathValue("title")

	var data struct {
		Rating float32 `json:"rating"`
	}

	err := json.NewDecoder(req.Body).Decode(&data)
	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	found := bs.collection.RateBookbyTitle(title, data.Rating)

	if !found {
		http.Error(w, "book not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (bs *bookServer) DeleteBookbyTitleHandler(w http.ResponseWriter, req *http.Request) {
	log.Printf("handling delete book by title at %s\n", req.URL.Path)

	title := req.PathValue("title")
	err := bs.collection.DeleteBookbyTitle(title)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (bs *bookServer) DeleteAllBooksHandler(w http.ResponseWriter, req *http.Request) {
	log.Printf("handling delete all books at %s\n", req.URL.Path)
	err := bs.collection.DeleteAllBooks()
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (bs *bookServer) AddNoteToBookHandler(w http.ResponseWriter, req *http.Request) {
	log.Printf("handling add note to book at %s\n", req.URL.Path)

	bookTitle := req.PathValue("title")

	type RequestNote struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}

	contentType := req.Header.Get("Content-Type")
	mediatype, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if mediatype != "application/json" {
		http.Error(w, "expect application/json Content-Type", http.StatusUnsupportedMediaType)
		return
	}

	dec := json.NewDecoder(req.Body)
	dec.DisallowUnknownFields()

	var rn RequestNote
	if err := dec.Decode(&rn); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if rn.Title == "" || rn.Content == "" {
		http.Error(w, "missing note title or content", http.StatusBadRequest)
		return
	}

	err = bs.collection.AddNoteToBook(bookTitle, rn.Title, rn.Content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (bs *bookServer) GetNotebyTitleHandler(w http.ResponseWriter, req *http.Request) {
	log.Printf("handling get note by title at %s\n", req.URL.Path)

	bookTitle := req.PathValue("title")
	noteTitle := req.PathValue("noteTitle")

	note, err := bs.collection.GetNotebyTitle(bookTitle, noteTitle)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	renderJson(w, note)
}

func (bs *bookServer) DeleteNoteByTitleHandler(w http.ResponseWriter, req *http.Request) {
	log.Printf("handling delete note by title at %s\n", req.URL.Path)

	bookTitle := req.PathValue("title")
	noteTitle := req.PathValue("noteTitle")

	err := bs.collection.DeleteNoteByTitle(bookTitle, noteTitle)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (bs *bookServer) DeleteAllNotesByBookHandler(w http.ResponseWriter, req *http.Request) {
	log.Printf("handling delete all notes by book at %s\n", req.URL.Path)

	bookTitle := req.PathValue("title")

	err := bs.collection.DeleteAllNotesByBook(bookTitle)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
