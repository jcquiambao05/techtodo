// Package server handles HTTP requests for TechTodo.
package server

import (
	"io/fs"
	"net/http"
)

// New returns the handler for the whole application.
// static holds the built web page. Its top level contains index.html.
//
// TODO: make the tests in server_test.go pass.
//  1. Create a router with http.NewServeMux.
//  2. GET /api/health returns the JSON {"status":"ok"}.
//  3. Any other path under /api/ returns 404.
//  4. Everything else is served from static.
func New(static fs.FS) http.Handler {
	return http.NotFoundHandler()
}
