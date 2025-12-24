package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type helloResponse struct {
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
	Path      string `json:"path"`
}

const homeHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Hello World - Go</title>
  <style>
    body { font-family: Arial, sans-serif; background: #f6f7f9; color: #111; margin: 0; }
    main { max-width: 720px; margin: 48px auto; background: #fff; padding: 32px; border-radius: 12px; box-shadow: 0 10px 30px rgba(0,0,0,0.08); }
    h1 { margin-top: 0; }
    code { background: #f0f0f0; padding: 2px 6px; border-radius: 6px; }
    a { color: #0b5fff; text-decoration: none; }
  </style>
</head>
<body>
  <main>
    <h1>Hello World</h1>
    <p>This page is rendered by a Go HTTP handler.</p>
    <p>Try the JSON API at <a href="/api/hello">/api/hello</a>.</p>
  </main>
</body>
</html>
`

func Home(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(homeHTML))
}

func HelloAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	name := r.URL.Query().Get("name")
	if name == "" {
		name = "World"
	}

	resp := helloResponse{
		Message:   fmt.Sprintf("Hello, %s!", name),
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Path:      r.URL.Path,
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}
