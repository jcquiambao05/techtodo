#!/usr/bin/env bash
# Starts the built app with a temporary database, answers the question, restarts
# the app and checks that the answer is still there. Run "make build" first.
set -euo pipefail
cd "$(dirname "$0")/.."

url=http://127.0.0.1:7070
dir="$(mktemp -d)"
pid=""

cleanup() {
  if [ -n "$pid" ]; then kill "$pid" 2>/dev/null || true; fi
  rm -rf "$dir"
}
trap cleanup EXIT

if curl -s -o /dev/null "$url"; then
  echo "Something already answers at $url. Stop it first." >&2
  exit 1
fi

start() {
  ./bin/techtodo -db "$dir/data/techtodo.db" &
  pid=$!
  curl -fsS --retry 10 --retry-connrefused --retry-delay 1 "$url/api/health"
}

# Fails when the app does not exit with 0.
stop() {
  kill -TERM "$pid"
  wait "$pid"
  pid=""
}

start
page="$(curl -fsS "$url/")"
grep -q '<title>TechTodo</title>' <<<"$page"
question="$(curl -fsS "$url/api/question")"
grep -q '"result":null' <<<"$question"
id="$(sed -E 's/^\{"id":"([^"]+)".*/\1/' <<<"$question")"
answer="$(curl -fsS -H 'Content-Type: application/json' -d '{"choice":"a"}' \
  "$url/api/questions/$id/answers")"
stop

start
saved="$(curl -fsS "$url/api/question")"
stop

if [[ "$saved" != *"\"result\":$answer"* ]]; then
  echo "The answer was lost after the restart: $saved" >&2
  exit 1
fi
echo "Smoke test passed: the answer is still there after a restart."
