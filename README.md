# NITE — News Intelligence Taxonomy Engine

A production-quality MVP that classifies news articles using LLM-powered taxonomy analysis.

## Prerequisites

- Go 1.22+
- An [OpenRouter](https://openrouter.ai) API key

## Setup

```bash
# 1. Set your API key
export OPENROUTER_API_KEY=sk-or-...

# Optional: override the model (default: google/gemma-3-27b-it)
export OPENROUTER_MODEL=google/gemma-3-27b-it

# 2. Fetch dependencies
go mod tidy

# 3. Run from the project root
go run ./cmd
```

Visit **http://localhost:8080**

## Project Structure

```
/cmd
  main.go          — HTTP server, route handlers
/internal
  types.go         — Taxonomy constants, request/response types
  extractor.go     — Article fetching + go-readability extraction
  classifier.go    — OpenRouter API client + JSON validation
  prompt.go        — Taxonomy classification prompt builder
/web
  index.html       — Single-page app shell
  app.js           — Vanilla JS classification flow
  style.css        — Dark theme UI
```

## How It Works

1. User pastes a news article URL
2. Backend fetches the page and extracts article text via `go-readability`
3. Article is truncated (first 2000 words + last 500 words if needed)
4. Prompt is built with the full taxonomy schema
5. OpenRouter LLM classifies into themes, genre, event type, stakeholders, geography, outcomes
6. JSON is validated against allowed taxonomy values
7. Results render as colored tags in the UI

## Taxonomy

| Field | Description |
|-------|-------------|
| Themes | 1–4 from 20 topic areas (Politics, Economy, Technology, ...) |
| Genre | One of 14 journalism genres (Breaking News, Analysis, ...) |
| Event Type | One of 27 event types (Election, Legislation, Crime, ...) |
| Stakeholders | Named actors with type + role |
| Geography | Countries, regions, cities mentioned |
| Outcomes | Positive / Negative / Neutral / Mixed / Uncertain |
| Confidence | 0.0–1.0 float from the model |

## Notes

- No database, no auth, no Docker — pure MVP
- Temperature is set to 0 for deterministic output
- Invalid taxonomy values are auto-corrected to safe fallbacks
- Articles behind paywalls will show an extraction error
