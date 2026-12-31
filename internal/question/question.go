// Package question reads and checks the quiz questions.
package question

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"path"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

var (
	topics = []string{"linux", "networking", "devops", "cloud", "ai", "system-design"}
	levels = []string{"beginner", "intermediate", "advanced"}
)

// Question is one multiple choice question.
type Question struct {
	ID          string   `yaml:"id"`
	Topic       string   `yaml:"topic"`
	Roles       []string `yaml:"roles"`
	Level       string   `yaml:"level"`
	Prompt      string   `yaml:"prompt"`
	Choices     []Choice `yaml:"choices"`
	Answer      string   `yaml:"answer"`
	Explanation string   `yaml:"explanation"`
	SourceURL   string   `yaml:"source_url"`
	Licence     string   `yaml:"licence"`
	Attribution string   `yaml:"attribution"`
	ReviewedBy  string   `yaml:"reviewed_by"`
	ReviewedAt  string   `yaml:"reviewed_at"`
}

// Choice is one possible answer.
type Choice struct {
	ID   string `yaml:"id"`
	Text string `yaml:"text"`
}

// HasChoice reports whether id is one of the choices.
func (q Question) HasChoice(id string) bool {
	return slices.ContainsFunc(q.Choices, func(c Choice) bool { return c.ID == id })
}

// Load reads every questions/*.yaml file in fsys, sorted by id.
func Load(fsys fs.FS) ([]Question, error) {
	files, err := fs.Glob(fsys, "questions/*.yaml")
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, errors.New("no question files found")
	}
	questions := make([]Question, 0, len(files))
	for _, file := range files {
		q, err := read(fsys, file)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		questions = append(questions, q)
	}
	slices.SortFunc(questions, func(a, b Question) int { return strings.Compare(a.ID, b.ID) })
	return questions, nil
}

func read(fsys fs.FS, file string) (Question, error) {
	data, err := fs.ReadFile(fsys, file)
	if err != nil {
		return Question{}, err
	}
	var q Question
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&q); err != nil {
		return Question{}, err
	}
	if err := dec.Decode(new(any)); !errors.Is(err, io.EOF) {
		return Question{}, errors.New("file must contain one YAML document")
	}
	return q, q.check(strings.TrimSuffix(path.Base(file), ".yaml"))
}

// check returns every problem in q. name is the file name without .yaml.
func (q Question) check(name string) error {
	var errs []error
	fail := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }

	for _, f := range []struct{ name, value string }{
		{"id", q.ID},
		{"topic", q.Topic},
		{"level", q.Level},
		{"prompt", q.Prompt},
		{"answer", q.Answer},
		{"explanation", q.Explanation},
		{"source_url", q.SourceURL},
		{"licence", q.Licence},
	} {
		if strings.TrimSpace(f.value) == "" {
			fail("%s is missing", f.name)
		}
	}
	if q.ID != name {
		fail("id %q does not match the file name", q.ID)
	}
	if !slices.Contains(topics, q.Topic) {
		fail("topic %q is not one of %v", q.Topic, topics)
	}
	if !slices.Contains(levels, q.Level) {
		fail("level %q is not one of %v", q.Level, levels)
	}
	if len(q.Choices) < 2 {
		fail("a question needs 2 or more choices")
	}
	seen := map[string]bool{}
	for _, c := range q.Choices {
		if strings.TrimSpace(c.ID) == "" || strings.TrimSpace(c.Text) == "" {
			fail("a choice has no id or no text")
		}
		if seen[c.ID] {
			fail("choice id %q is used twice", c.ID)
		}
		seen[c.ID] = true
	}
	if !q.HasChoice(q.Answer) {
		fail("answer %q is not the id of a choice", q.Answer)
	}
	if u, err := url.Parse(q.SourceURL); err != nil || u.Scheme != "https" || u.Hostname() == "" {
		fail("source_url %q is not an https URL", q.SourceURL)
	}
	return errors.Join(errs...)
}
