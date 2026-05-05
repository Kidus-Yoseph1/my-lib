package main

import (
	"log"
	"net/http"
	"os"

	"example.com/internal/handlers"
)

func main() {
	mux := http.NewServeMux()
	server := handlers.NewBookServer()

	// COLLECTION LEVEL (4 Handlers)
	mux.HandleFunc("POST /book", server.AddBookHandler)
	mux.HandleFunc("GET /books", server.GetAllBooksHandler)
	mux.HandleFunc("DELETE /books", server.DeleteAllBooksHandler)

	mux.HandleFunc("DELETE /book/t/{title}/notes", server.DeleteAllNotesByBookHandler)

	// --- BOOK SEARCH & FILTERS
	mux.HandleFunc("GET /book/t/{title}", server.GetBookbyTitleHandler)
	mux.HandleFunc("GET /book/a/{author}", server.GetBooksbyAuthorHandler)
	mux.HandleFunc("GET /book/s/{status}", server.GetBooksbyStatusHandler)
	mux.HandleFunc("GET /book/tag/{tags}", server.GetBooksbyTagsHandler)

	// BOOK ACTIONS (2 Handlers)
	mux.HandleFunc("POST /book/t/{title}/rate", server.RateBookbyTitleHandler)
	mux.HandleFunc("DELETE /book/t/{title}", server.DeleteBookbyTitleHandler)

	//NOTE MANAGEMENT (3 Handlers
	mux.HandleFunc("POST /book/t/{title}/note", server.AddNoteToBookHandler)
	mux.HandleFunc("GET /book/t/{title}/note/{noteTitle}", server.GetNotebyTitleHandler)
	mux.HandleFunc("DELETE /book/t/{title}/note/{noteTitle}", server.DeleteNoteByTitleHandler)

	// Fallback for missing env var
	port := os.Getenv("SERVERPORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
