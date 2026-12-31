package server

import (
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jcquiambao05/techtodo/internal/question"
	"github.com/jcquiambao05/techtodo/internal/store"
)

var static = fstest.MapFS{
	"index.html":    {Data: []byte("<h1>TechTodo</h1>")},
	"assets/app.js": {Data: []byte("console.log('app')")},
}

// The first question is not the first by id.
var questions = []question.Question{
	{
		ID:          "memory",
		Topic:       "linux",
		Level:       "beginner",
		Prompt:      "Which command shows free memory?",
		Choices:     []question.Choice{{ID: "a", Text: "ls"}, {ID: "b", Text: "free"}, {ID: "c", Text: "cd"}},
		Answer:      "b",
		Explanation: "It prints the memory totals.",
		SourceURL:   "https://example.org/memory",
		Licence:     "CC BY 4.0",
	},
	{
		ID:          "cpu",
		Topic:       "devops",
		Level:       "advanced",
		Prompt:      "Which command shows load?",
		Choices:     []question.Choice{{ID: "a", Text: "uptime"}, {ID: "b", Text: "pwd"}},
		Answer:      "a",
		Explanation: "It prints three averages.",
		SourceURL:   "https://example.org/cpu",
		Licence:     "CC BY 4.0",
	},
}

func openStore(t *testing.T, path string) *store.Store {
	t.Helper()
	s, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func newServer(t *testing.T) http.Handler {
	t.Helper()
	return New(static, questions, openStore(t, filepath.Join(t.TempDir(), "app.db")))
}

func send(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	return send(h, httptest.NewRequest(http.MethodGet, path, nil))
}

func answerRequest(id, body string) *http.Request {
	url := "http://127.0.0.1:7070/api/questions/" + id + "/answers"
	req := httptest.NewRequest(http.MethodPost, url, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

// decode checks the status and media type and returns the JSON object.
func decode(t *testing.T, rec *httptest.ResponseRecorder, status int) map[string]any {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, status, rec.Body)
	}
	mediaType, _, err := mime.ParseMediaType(rec.Header().Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", rec.Header().Get("Content-Type"))
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not a JSON object: %v", err)
	}
	return body
}

func answer(t *testing.T, h http.Handler, id, choice string) map[string]any {
	t.Helper()
	return decode(t, send(h, answerRequest(id, `{"choice":"`+choice+`"}`)), http.StatusCreated)
}

func result(t *testing.T, h http.Handler) any {
	t.Helper()
	body := decode(t, get(h, "/api/question"), http.StatusOK)
	res, ok := body["result"]
	if !ok {
		t.Fatal("no result field")
	}
	return res
}

func TestHealthReturnsOK(t *testing.T) {
	body := decode(t, get(newServer(t), "/api/health"), http.StatusOK)

	if want := map[string]any{"status": "ok"}; !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}

func TestUnknownAPIPathIsNotFound(t *testing.T) {
	h := newServer(t)
	for _, path := range []string{"/api/missing", "/api/question/missing", "/api/questions/memory/missing"} {
		t.Run(path, func(t *testing.T) {
			if rec := get(h, path); rec.Code != http.StatusNotFound {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
			}
		})
	}
}

func TestServesWebPage(t *testing.T) {
	h := newServer(t)
	tests := []struct{ path, want string }{
		{"/", "<h1>TechTodo</h1>"},
		{"/assets/app.js", "console.log('app')"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := get(h, tt.path)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			if !strings.Contains(rec.Body.String(), tt.want) {
				t.Errorf("body = %q, want it to contain %q", rec.Body.String(), tt.want)
			}
		})
	}
}

// The exact comparison also fails when an extra field reveals the answer.
func TestUnansweredQuestionHidesAnswer(t *testing.T) {
	rec := get(newServer(t), "/api/question")

	got := decode(t, rec, http.StatusOK)
	want := map[string]any{
		"id":     "memory",
		"topic":  "linux",
		"level":  "beginner",
		"prompt": "Which command shows free memory?",
		"choices": []any{
			map[string]any{"id": "a", "text": "ls"},
			map[string]any{"id": "b", "text": "free"},
			map[string]any{"id": "c", "text": "cd"},
		},
		"result": nil,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("body = %v, want %v", got, want)
	}
}

func TestAnswer(t *testing.T) {
	tests := []struct {
		name, choice string
		correct      bool
	}{
		{"correct", "b", true},
		{"wrong", "a", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newServer(t)
			before := time.Now().Truncate(time.Millisecond)
			got := answer(t, h, "memory", tt.choice)
			after := time.Now()

			text, _ := got["answered_at"].(string)
			at, err := time.Parse(time.RFC3339, text)
			if err != nil {
				t.Fatalf("answered_at: %v", err)
			}
			if !strings.HasSuffix(text, "Z") {
				t.Errorf("answered_at = %q, want UTC", text)
			}
			if at.Before(before) || at.After(after) {
				t.Errorf("answered_at = %v, want between %v and %v", at, before, after)
			}
			want := map[string]any{
				"choice":         tt.choice,
				"correct":        tt.correct,
				"correct_choice": "b",
				"explanation":    "It prints the memory totals.",
				"source_url":     "https://example.org/memory",
				"answered_at":    text,
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("body = %v, want %v", got, want)
			}
			if res := result(t, h); !reflect.DeepEqual(res, any(got)) {
				t.Errorf("result = %v, want the POST response %v", res, got)
			}
		})
	}
}

func TestResultIsNewestAnswer(t *testing.T) {
	h := newServer(t)
	for _, choice := range []string{"a", "b", "c"} {
		want := answer(t, h, "memory", choice)
		if got := result(t, h); !reflect.DeepEqual(got, any(want)) {
			t.Errorf("result = %v, want %v", got, want)
		}
	}
}

func TestAnswerToOtherQuestion(t *testing.T) {
	h := newServer(t)

	got := answer(t, h, "cpu", "a")

	if got["correct"] != true || got["explanation"] != "It prints three averages." {
		t.Errorf("body = %v, want the result of question cpu", got)
	}
	if res := result(t, h); res != nil {
		t.Errorf("result of the first question = %v, want null", res)
	}
}

func TestResultSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	s := openStore(t, path)
	want := answer(t, New(static, questions, s), "memory", "b")
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	h := New(static, questions, openStore(t, path))

	if got := result(t, h); !reflect.DeepEqual(got, any(want)) {
		t.Errorf("result = %v, want %v", got, want)
	}
}

// padded returns a valid body of the given size.
func padded(size int) string {
	const start, end = `{"choice":`, `"b"}`
	return start + strings.Repeat(" ", size-len(start)-len(end)) + end
}

func TestAnswerAccepts(t *testing.T) {
	const ok = `{"choice":"b"}`
	tests := []struct {
		name, body    string
		header, value string
	}{
		{"largest body", padded(4096), "", ""},
		{"same origin", ok, "Origin", "http://127.0.0.1:7070"},
		{"same origin fetch", ok, "Sec-Fetch-Site", "same-origin"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := answerRequest("memory", tt.body)
			if tt.header != "" {
				req.Header.Set(tt.header, tt.value)
			}
			decode(t, send(newServer(t), req), http.StatusCreated)
		})
	}
}

func TestAnswerRejects(t *testing.T) {
	const ok = `{"choice":"b"}`
	tests := []struct {
		name, id, body string
		header, value  string
		want           int
	}{
		{"unknown question", "missing", ok, "", "", http.StatusNotFound},
		{"empty body", "memory", "", "", "", http.StatusBadRequest},
		{"not JSON", "memory", "choice=b", "", "", http.StatusBadRequest},
		{"cut off JSON", "memory", `{"choice":"b"`, "", "", http.StatusBadRequest},
		{"not an object", "memory", `["b"]`, "", "", http.StatusBadRequest},
		{"unknown field", "memory", `{"choice":"b","correct":true}`, "", "", http.StatusBadRequest},
		{"second object", "memory", ok + ok, "", "", http.StatusBadRequest},
		{"text after object", "memory", ok + " x", "", "", http.StatusBadRequest},
		{"missing choice", "memory", `{}`, "", "", http.StatusBadRequest},
		{"null", "memory", `null`, "", "", http.StatusBadRequest},
		{"empty choice", "memory", `{"choice":""}`, "", "", http.StatusBadRequest},
		{"unknown choice", "memory", `{"choice":"d"}`, "", "", http.StatusBadRequest},
		{"choice of another type", "memory", `{"choice":1}`, "", "", http.StatusBadRequest},
		{"text content type", "memory", ok, "Content-Type", "text/plain", http.StatusUnsupportedMediaType},
		{"no content type", "memory", ok, "Content-Type", "", http.StatusUnsupportedMediaType},
		{"large body", "memory", padded(4097), "", "", http.StatusRequestEntityTooLarge},
		{"large body after object", "memory", ok + strings.Repeat(" ", 4096), "", "", http.StatusRequestEntityTooLarge},
		{"cross-site fetch", "memory", ok, "Sec-Fetch-Site", "cross-site", http.StatusForbidden},
		{"other origin", "memory", ok, "Origin", "https://example.com", http.StatusForbidden},
		{"other port", "memory", ok, "Origin", "http://127.0.0.1:3000", http.StatusForbidden},
		{"null origin", "memory", ok, "Origin", "null", http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := openStore(t, filepath.Join(t.TempDir(), "app.db"))
			req := answerRequest(tt.id, tt.body)
			if tt.header != "" {
				req.Header.Set(tt.header, tt.value)
			}

			rec := send(New(static, questions, s), req)

			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
			// A server whose first question has the requested id shows any saved answer.
			q := questions[0]
			q.ID = tt.id
			if res := result(t, New(static, []question.Question{q}, s)); res != nil {
				t.Errorf("saved %v, want nothing saved", res)
			}
		})
	}
}
