# The API contract

One contract for the backend, the web UI and the CLI (US-4.3, D-004).

| File | What it is |
| --- | --- |
| `openapi.yaml` | The API in OpenAPI 3.1: paths, bodies, statuses, the error shape |
| `examples/*.json` | Request and response pairs: the executable part, replayed by every part |

## An example file

```json
{
  "description": "What the steps show",
  "settings": {"MAX_TODOS": "1"},
  "steps": [
    {
      "request": {"method": "POST", "path": "/api/todos", "headers": {"Content-Type": "application/json"},
                  "body": {"title": "Buy milk"}},
      "response": {"status": 201, "headers": {"Location": "/api/todos/1"},
                   "body": {"id": "1", "title": "Buy milk", "done": false, "createdAt": "2026-12-14T09:00:00Z"}}
    }
  ]
}
```

| Key | Meaning |
| --- | --- |
| `settings` | Optional backend settings (environment variables) for this file; the rest are defaults |
| `steps` | Run in order against a new, empty server |
| `request.body` | A JSON body; `request.rawBody` instead is sent as the exact text (for bodies that aren't JSON) |
| `request.headers` | Sent as given; a client adds only its transport headers (`Host`, `Content-Length`, `User-Agent`). A `Host` here replaces the client's own |
| `response.headers` | Each named header must match; `null` means the header must be absent. Others are not checked |
| `response.body` | The JSON body; no `body` means an empty one |

## How each part replays them

| Part | Does | Test |
| --- | --- | --- |
| Backend | Sends every request to the real handler and matches the status, the named headers and the JSON body. An `id` matches any non-empty string, and later paths, bodies and headers use the id the server gave; a `createdAt` matches any RFC 3339 UTC time. It also checks that `openapi.yaml` and the examples name the same paths, methods and statuses | `backend/internal/api/contract_test.go` |
| Web UI | Parses every response with its client: successes into typed values, errors into the error shape | Spec 003 |
| CLI | Serves every response from a test server, parses it, and matches the requests it sends | Spec 004 |

Change the API by changing these files first; each part's contract test then shows what has to follow.
