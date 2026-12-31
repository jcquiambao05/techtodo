import { type FormEvent, useEffect, useState } from "react";

type Result = {
  choice: string;
  correct: boolean;
  correct_choice: string;
  explanation: string;
  source_url: string;
  answered_at: string;
};

type Question = {
  id: string;
  topic: string;
  level: string;
  prompt: string;
  choices: { id: string; text: string }[];
  result: Result | null;
};

export function QuestionCard() {
  const [question, setQuestion] = useState<Question | null>(null);
  const [choice, setChoice] = useState("");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    const controller = new AbortController();
    fetch("/api/question", { signal: controller.signal })
      .then(async (response) => {
        if (!response.ok) throw new Error(`status ${response.status}`);
        const loaded: Question = await response.json();
        setQuestion(loaded);
        setChoice(loaded.result?.choice ?? "");
      })
      .catch(() => {
        if (!controller.signal.aborted) setError("The question could not be loaded.");
      });
    return () => controller.abort();
  }, []);

  if (!question) return <p role="status">{error || "Loading the question"}</p>;

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (!question) return;
    setSaving(true);
    setError("");
    try {
      const response = await fetch(`/api/questions/${question.id}/answers`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ choice }),
      });
      if (!response.ok) throw new Error(`status ${response.status}`);
      setQuestion({ ...question, result: await response.json() });
    } catch {
      setError("The answer was not saved. Try again.");
    } finally {
      setSaving(false);
    }
  }

  const { result } = question;
  const textOf = (id: string) => question.choices.find((c) => c.id === id)?.text ?? id;

  return (
    <form onSubmit={submit}>
      <p>
        {question.topic}, {question.level}
      </p>
      <fieldset disabled={saving}>
        <legend>{question.prompt}</legend>
        {question.choices.map((c) => (
          <label key={c.id}>
            <input
              type="radio"
              name="choice"
              value={c.id}
              checked={choice === c.id}
              onChange={() => setChoice(c.id)}
              required
            />
            {c.text}
          </label>
        ))}
      </fieldset>
      <button type="submit" disabled={saving}>
        Submit answer
      </button>
      <div role="status">
        {error && <p>{error}</p>}
        {result && (
          <>
            <h2>{result.correct ? "Correct" : "Not correct"}</h2>
            <p>Your answer: {textOf(result.choice)}</p>
            {!result.correct && <p>Correct answer: {textOf(result.correct_choice)}</p>}
            <p>{result.explanation}</p>
            <p>
              <a href={result.source_url} target="_blank" rel="noreferrer">
                Source
              </a>
              {", answered "}
              {new Date(result.answered_at).toLocaleString()}
            </p>
          </>
        )}
      </div>
    </form>
  );
}
