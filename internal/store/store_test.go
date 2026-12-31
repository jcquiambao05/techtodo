package store

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

var noon = time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)

func open(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func save(t *testing.T, s *Store, a Answer) {
	t.Helper()
	if err := s.SaveAnswer(t.Context(), a); err != nil {
		t.Fatal(err)
	}
}

// checkLast compares times to the millisecond, the precision the store promises.
func checkLast(t *testing.T, s *Store, want Answer) {
	t.Helper()
	got, ok, err := s.LastAnswer(t.Context(), want.UserID, want.QuestionID)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatalf("no answer for user %d, question %q", want.UserID, want.QuestionID)
	}
	if got.AnsweredAt.Sub(want.AnsweredAt).Abs() >= time.Millisecond {
		t.Errorf("AnsweredAt = %v, want %v", got.AnsweredAt, want.AnsweredAt)
	}
	got.AnsweredAt = want.AnsweredAt
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func checkNone(t *testing.T, s *Store, userID int64, questionID string) {
	t.Helper()
	_, ok, err := s.LastAnswer(t.Context(), userID, questionID)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Errorf("found an answer for user %d, question %q, want none", userID, questionID)
	}
}

func TestOpenCreatesFile(t *testing.T) {
	tests := []struct{ name, path string }{
		{"existing folder", "app.db"},
		{"missing folders", "one/two/app.db"},
		{"special characters", "my data?a=1#b%20c/app.db"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), tt.path)
			s := open(t, path)

			checkNone(t, s, 1, "cpu")
			if _, err := os.Stat(path); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestSaveAnswer(t *testing.T) {
	for _, correct := range []bool{true, false} {
		t.Run(fmt.Sprintf("correct=%t", correct), func(t *testing.T) {
			s := open(t, filepath.Join(t.TempDir(), "app.db"))
			a := Answer{UserID: 1, QuestionID: "cpu", Choice: "a", Correct: correct, AnsweredAt: noon}

			save(t, s, a)

			checkLast(t, s, a)
		})
	}
}

func TestAnsweredAtIsUTCWithMilliseconds(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	at := noon.Add(123456789 * time.Nanosecond).In(time.FixedZone("", 5*60*60+30*60))
	save(t, s, Answer{UserID: 1, QuestionID: "cpu", Choice: "a", AnsweredAt: at})

	got, _, err := s.LastAnswer(t.Context(), 1, "cpu")
	if err != nil {
		t.Fatal(err)
	}
	const layout = "2006-01-02T15:04:05.000Z07:00"
	if text := got.AnsweredAt.Format(layout); text != "2026-12-31T12:00:00.123Z" {
		t.Errorf("AnsweredAt = %s, want 2026-12-31T12:00:00.123Z", text)
	}
}

// The times are in order, but would be out of order if compared as local or
// shortened text. The last two are equal, so the one saved last is the newest.
func TestLastAnswerIsNewest(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	answers := []Answer{
		{Choice: "a", Correct: true, AnsweredAt: noon.Add(-time.Hour).In(time.FixedZone("", 5*60*60))},
		{Choice: "b", AnsweredAt: noon},
		{Choice: "c", AnsweredAt: noon.Add(500 * time.Millisecond)},
		{Choice: "a", Correct: true, AnsweredAt: noon.Add(500 * time.Millisecond)},
	}
	for _, a := range answers {
		a.UserID, a.QuestionID = 1, "cpu"
		save(t, s, a)
		checkLast(t, s, a)
	}
}

func TestAnswersAreSeparate(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	first := Answer{UserID: 1, QuestionID: "cpu", Choice: "a", Correct: true, AnsweredAt: noon}
	save(t, s, first)
	checkNone(t, s, 2, "cpu")
	checkNone(t, s, 1, "memory")

	otherUser := Answer{UserID: 2, QuestionID: "cpu", Choice: "b", AnsweredAt: noon.Add(time.Minute)}
	otherQuestion := Answer{UserID: 1, QuestionID: "memory", Choice: "c", AnsweredAt: noon.Add(2 * time.Minute)}
	save(t, s, otherUser)
	save(t, s, otherQuestion)

	checkLast(t, s, first)
	checkLast(t, s, otherUser)
	checkLast(t, s, otherQuestion)
}

func TestAnswersSurviveReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	s := open(t, path)
	a := Answer{UserID: 1, QuestionID: "cpu", Choice: "a", Correct: true, AnsweredAt: noon}
	b := Answer{UserID: 2, QuestionID: "memory", Choice: "b", AnsweredAt: noon}
	save(t, s, a)
	save(t, s, b)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	s = open(t, path)

	checkLast(t, s, a)
	checkLast(t, s, b)
}

// Each save has its own question, so a lost answer is visible.
func TestConcurrentSaves(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	answers := make([]Answer, 100)
	var wg sync.WaitGroup
	for i := range answers {
		answers[i] = Answer{
			UserID:     int64(i%3 + 1),
			QuestionID: fmt.Sprintf("q-%d", i),
			Choice:     "a",
			AnsweredAt: noon,
		}
		wg.Go(func() {
			if err := s.SaveAnswer(t.Context(), answers[i]); err != nil {
				t.Errorf("save %d: %v", i, err)
			}
		})
	}
	wg.Wait()

	for _, a := range answers {
		checkLast(t, s, a)
	}
}

// Reads the table directly, because LastAnswer shows only the newest answer.
func TestOldAnswersAreKept(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	for _, choice := range []string{"a", "b", "a"} {
		save(t, s, Answer{UserID: 1, QuestionID: "cpu", Choice: choice, AnsweredAt: noon})
	}

	var got string
	err := s.db.QueryRow(`SELECT group_concat(choice, '' ORDER BY id) FROM answer`).Scan(&got)
	if err != nil {
		t.Fatal(err)
	}
	if got != "aba" {
		t.Errorf("saved choices = %q, want \"aba\"", got)
	}
}
