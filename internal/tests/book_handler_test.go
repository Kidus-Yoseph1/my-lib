package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/internal/handlers"
)

func TestAddAndGetBook(t *testing.T) {
	server := handlers.NewBookServer()

	bookData := map[string]interface{}{
		"title":  "The Go Programming Language",
		"author": "Alan Donovan",
		"status": "unread",
	}
	body, _ := json.Marshal(bookData)

	// test POST /book (AddBookHandler)
	req := httptest.NewRequest("POST", "/book", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.AddBookHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	// test GET /book/t/{title} (GetBookbyTitleHandler)
	reqGet := httptest.NewRequest("GET", "/book/t/The%20Go%20Programming%20Language", nil)
	reqGet.SetPathValue("title", "The Go Programming Language")
	wGet := httptest.NewRecorder()

	server.GetBookbyTitleHandler(wGet, reqGet)

	if wGet.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", wGet.Code)
	}
}
