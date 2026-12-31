package content

import (
	"testing"

	"github.com/jcquiambao05/techtodo/internal/question"
)

func TestQuestionsAreValid(t *testing.T) {
	if _, err := question.Load(Files); err != nil {
		t.Error(err)
	}
}
