package question

import (
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

// valid has only the required fields, one per line.
const valid = `id: cpu-load
topic: linux
level: beginner
prompt: What does load mean?
choices:
  - id: a
    text: Waiting work
  - id: b
    text: Free memory
answer: a
explanation: Load counts waiting tasks.
source_url: https://example.org/load
licence: CC BY 4.0
`

func file(text string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(text)}
}

func TestLoadReadsAllFields(t *testing.T) {
	text := valid + `roles: [sre, admin]
attribution: Example authors
reviewed_by: Sam
reviewed_at: "2026-12-31"
`
	got, err := Load(fstest.MapFS{"questions/cpu-load.yaml": file(text)})
	if err != nil {
		t.Fatal(err)
	}
	want := []Question{{
		ID:          "cpu-load",
		Topic:       "linux",
		Roles:       []string{"sre", "admin"},
		Level:       "beginner",
		Prompt:      "What does load mean?",
		Choices:     []Choice{{ID: "a", Text: "Waiting work"}, {ID: "b", Text: "Free memory"}},
		Answer:      "a",
		Explanation: "Load counts waiting tasks.",
		SourceURL:   "https://example.org/load",
		Licence:     "CC BY 4.0",
		Attribution: "Example authors",
		ReviewedBy:  "Sam",
		ReviewedAt:  "2026-12-31",
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestLoadAccepts(t *testing.T) {
	tests := []struct{ name, old, new string }{
		{"required fields only", "", ""},
		{"empty review fields", "licence:", "reviewed_by: \"\"\nreviewed_at: \"\"\nlicence:"},
		{"topic networking", "topic: linux", "topic: networking"},
		{"topic devops", "topic: linux", "topic: devops"},
		{"topic cloud", "topic: linux", "topic: cloud"},
		{"topic ai", "topic: linux", "topic: ai"},
		{"topic system-design", "topic: linux", "topic: system-design"},
		{"level intermediate", "level: beginner", "level: intermediate"},
		{"level advanced", "level: beginner", "level: advanced"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := strings.Replace(valid, tt.old, tt.new, 1)
			got, err := Load(fstest.MapFS{"questions/cpu-load.yaml": file(text)})
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 {
				t.Errorf("got %d questions, want 1", len(got))
			}
		})
	}
}

// File names sort differently from ids here: "cpu-load.yaml" is before "cpu.yaml".
func TestLoadSortsByID(t *testing.T) {
	fsys := fstest.MapFS{
		"questions/README.md": file("not a question"),
		"other.yaml":          file("not a question"),
	}
	want := []string{"cpu", "cpu-load", "memory"}
	for _, id := range want {
		fsys["questions/"+id+".yaml"] = file(strings.Replace(valid, "id: cpu-load", "id: "+id, 1))
	}

	questions, err := Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, q := range questions {
		got = append(got, q.ID)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ids = %v, want %v", got, want)
	}
}

func TestLoadRejects(t *testing.T) {
	const choices = `choices:
  - id: a
    text: Waiting work
  - id: b
    text: Free memory
`
	type test struct{ name, old, new string }
	tests := []test{
		{"empty file", valid, ""},
		{"broken YAML", "topic: linux", "topic: [linux"},
		{"unknown field", "topic: linux", "topic: linux\ncolour: red"},
		{"unknown field in a choice", "text: Free memory", "text: Free memory\n    colour: red"},
		{"id differs from file name", "id: cpu-load", "id: cpu"},
		{"unknown topic", "topic: linux", "topic: cooking"},
		{"unknown level", "level: beginner", "level: expert"},
		{"no choices", choices, ""},
		{"one choice", "  - id: b\n    text: Free memory\n", ""},
		{"blank choice id", "- id: b", `- id: " "`},
		{"missing choice id", "- id: b\n    text:", "- text:"},
		{"blank choice text", "text: Free memory", `text: " "`},
		{"missing choice text", "    text: Free memory\n", ""},
		{"duplicate choice id", "- id: b", "- id: a"},
		{"answer is not a choice", "answer: a", "answer: c"},
		{"answer is a choice text", "answer: a", "answer: Waiting work"},
		{"http URL", "https://example.org/load", "http://example.org/load"},
		{"URL without scheme", "https://example.org/load", "example.org/load"},
		{"URL without host", "https://example.org/load", "https:///load"},
		{"URL with only a port", "https://example.org/load", "https://:443/load"},
	}
	for _, line := range []string{
		"id: cpu-load",
		"topic: linux",
		"level: beginner",
		"prompt: What does load mean?",
		"answer: a",
		"explanation: Load counts waiting tasks.",
		"source_url: https://example.org/load",
		"licence: CC BY 4.0",
	} {
		field, _, _ := strings.Cut(line, ":")
		tests = append(tests,
			test{"missing " + field, line + "\n", ""},
			test{"blank " + field, line, field + `: "  "`},
		)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := strings.Replace(valid, tt.old, tt.new, 1)
			if text == valid {
				t.Fatal("the case does not change the valid file")
			}
			_, err := Load(fstest.MapFS{
				"questions/cpu-load.yaml": file(text),
				"questions/memory.yaml":   file(strings.Replace(valid, "id: cpu-load", "id: memory", 1)),
			})
			if err == nil {
				t.Fatal("no error")
			}
			if !strings.Contains(err.Error(), "cpu-load.yaml") {
				t.Errorf("error %q does not contain the file name", err)
			}
		})
	}
}

func TestLoadRejectsNoFiles(t *testing.T) {
	tests := []struct {
		name string
		fsys fstest.MapFS
	}{
		{"empty", fstest.MapFS{}},
		{"no YAML files", fstest.MapFS{"questions/README.md": file("text")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Load(tt.fsys); err == nil {
				t.Error("no error")
			}
		})
	}
}
