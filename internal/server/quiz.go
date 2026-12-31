package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"slices"
	"time"

	"github.com/jcquiambao05/techtodo/internal/question"
	"github.com/jcquiambao05/techtodo/internal/store"
)

const (
	localUser     = 1 // The app has one user until accounts exist.
	maxAnswerBody = 4096
)

type quiz struct {
	questions []question.Question
	answers   *store.Store
}

// questionView leaves out the correct choice and the explanation. They are sent
// only in Result, after the learner has answered.
type questionView struct {
	ID      string       `json:"id"`
	Topic   string       `json:"topic"`
	Level   string       `json:"level"`
	Prompt  string       `json:"prompt"`
	Choices []choiceView `json:"choices"`
	Result  *resultView  `json:"result"`
}

type choiceView struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type resultView struct {
	Choice        string    `json:"choice"`
	Correct       bool      `json:"correct"`
	CorrectChoice string    `json:"correct_choice"`
	Explanation   string    `json:"explanation"`
	SourceURL     string    `json:"source_url"`
	AnsweredAt    time.Time `json:"answered_at"`
}

func newResultView(q question.Question, a store.Answer) *resultView {
	return &resultView{
		Choice:        a.Choice,
		Correct:       a.Correct,
		CorrectChoice: q.Answer,
		Explanation:   q.Explanation,
		SourceURL:     q.SourceURL,
		AnsweredAt:    a.AnsweredAt,
	}
}

func (z *quiz) show(w http.ResponseWriter, r *http.Request) {
	if len(z.questions) == 0 {
		http.NotFound(w, r)
		return
	}
	q := z.questions[0]
	view := questionView{ID: q.ID, Topic: q.Topic, Level: q.Level, Prompt: q.Prompt}
	for _, c := range q.Choices {
		view.Choices = append(view.Choices, choiceView(c))
	}
	last, found, err := z.answers.LastAnswer(r.Context(), localUser, q.ID)
	if err != nil {
		serverError(w, err)
		return
	}
	if found {
		view.Result = newResultView(q, last)
	}
	writeJSON(w, http.StatusOK, view)
}

func (z *quiz) answer(w http.ResponseWriter, r *http.Request) {
	i := slices.IndexFunc(z.questions, func(q question.Question) bool { return q.ID == r.PathValue("id") })
	if i < 0 {
		http.NotFound(w, r)
		return
	}
	q := z.questions[i]

	if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mediaType != "application/json" {
		http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxAnswerBody))
	if err != nil {
		if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
			http.Error(w, "the request is too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "the request could not be read", http.StatusBadRequest)
		return
	}
	choice, err := readChoice(body)
	if err != nil || !q.HasChoice(choice) {
		http.Error(w, `the request must be {"choice":"<id of a choice>"}`, http.StatusBadRequest)
		return
	}

	a := store.Answer{
		UserID:     localUser,
		QuestionID: q.ID,
		Choice:     choice,
		Correct:    choice == q.Answer,
		AnsweredAt: time.Now().UTC().Truncate(time.Millisecond), // The precision of the store.
	}
	if err := z.answers.SaveAnswer(r.Context(), a); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, newResultView(q, a))
}

func readChoice(body []byte) (string, error) {
	var in struct {
		Choice string `json:"choice"`
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		return "", err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return "", errors.New("extra data after the object")
	}
	return in.Choice, nil
}
