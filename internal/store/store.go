// Package store saves the learner's answers in SQLite.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite" // Adds the "sqlite" driver.
)

// Rows are only added, never changed. answered_at is Unix time in milliseconds.
const schema = `
CREATE TABLE IF NOT EXISTS answer (
	id          INTEGER PRIMARY KEY,
	user_id     INTEGER NOT NULL,
	question_id TEXT    NOT NULL,
	choice      TEXT    NOT NULL,
	correct     INTEGER NOT NULL CHECK (correct IN (0, 1)),
	answered_at INTEGER NOT NULL
) STRICT;
CREATE INDEX IF NOT EXISTS answer_by_question ON answer (user_id, question_id);
`

// Answer is one attempt at a question.
type Answer struct {
	UserID     int64
	QuestionID string
	Choice     string
	Correct    bool
	AnsweredAt time.Time
}

// Store is a SQLite database. It is safe for concurrent use.
type Store struct{ db *sql.DB }

// Open opens the database file and creates it when it is missing.
func Open(path string) (*Store, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	dsn := url.URL{
		Scheme:   "file",
		OmitHost: true,
		Path:     path,
		RawQuery: "_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)",
	}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	// SQLite allows one writer at a time. One connection makes writers queue
	// here instead of failing with "database is locked".
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		return nil, errors.Join(fmt.Errorf("open %s: %w", path, err), db.Close())
	}
	return &Store{db}, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// SaveAnswer adds one answer.
func (s *Store) SaveAnswer(ctx context.Context, a Answer) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO answer (user_id, question_id, choice, correct, answered_at) VALUES (?, ?, ?, ?, ?)`,
		a.UserID, a.QuestionID, a.Choice, a.Correct, a.AnsweredAt.UnixMilli())
	return err
}

// LastAnswer returns the newest answer. The bool is false when there is none.
func (s *Store) LastAnswer(ctx context.Context, userID int64, questionID string) (Answer, bool, error) {
	a := Answer{UserID: userID, QuestionID: questionID}
	var answeredAt int64
	err := s.db.QueryRowContext(ctx,
		`SELECT choice, correct, answered_at FROM answer
		 WHERE user_id = ? AND question_id = ? ORDER BY id DESC LIMIT 1`,
		userID, questionID).Scan(&a.Choice, &a.Correct, &answeredAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Answer{}, false, nil
	}
	if err != nil {
		return Answer{}, false, err
	}
	a.AnsweredAt = time.UnixMilli(answeredAt).UTC()
	return a, true, nil
}
