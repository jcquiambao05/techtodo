import { useEffect, useState } from "react";
import { QuestionCard } from "./QuestionCard";

type ServerStatus = "checking" | "running" | "unreachable";

export function App() {
  const [status, setStatus] = useState<ServerStatus>("checking");

  useEffect(() => {
    const controller = new AbortController();
    fetch("/api/health", { signal: controller.signal })
      .then((response) => setStatus(response.ok ? "running" : "unreachable"))
      .catch(() => {
        if (!controller.signal.aborted) setStatus("unreachable");
      });
    return () => controller.abort();
  }, []);

  return (
    <main>
      <h1>TechTodo</h1>
      <p>Learn the job by doing it.</p>
      <p role="status">Server: {status}</p>
      <QuestionCard />
    </main>
  );
}
