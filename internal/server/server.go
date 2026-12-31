// Package server handles HTTP requests for TechTodo.
package server

import (
	"encoding/json"
	"io/fs"
	"log"
	"net/http"

	"github.com/jcquiambao05/techtodo/internal/question"
	"github.com/jcquiambao05/techtodo/internal/store"
)

// New returns the handler for the whole application.
// static holds the built web page. Its top level contains index.html.
func New(static fs.FS, questions []question.Question, answers *store.Store) http.Handler {
	quiz := &quiz{questions, answers}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/question", quiz.show)
	mux.HandleFunc("POST /api/questions/{id}/answers", quiz.answer)
	mux.HandleFunc("/api/", http.NotFound)
	mux.Handle("/", http.FileServerFS(static))

	// Stops other websites from sending answers through the learner's browser.
	return http.NewCrossOriginProtection().Handler(mux)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("write response: %v", err)
	}
}

func serverError(w http.ResponseWriter, err error) {
	log.Printf("server error: %v", err)
	http.Error(w, "internal server error", http.StatusInternalServerError)
}
