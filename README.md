# Go Hello World (Web + API)

A tiny Go project that serves a Hello World web page and a JSON API. It includes:

- A local HTTP server that binds to `0.0.0.0` by default.
- Serverless-style handlers you can deploy on Vercel-like platforms.
- A simple HTML page and a JSON API endpoint.

## Endpoints

- Web page: `GET /`
- API: `GET /api/hello` (optional `?name=YourName`)

## Project layout

- `cmd/server/main.go` - local server entrypoint (binds to `0.0.0.0`).
- `internal/handlers/handlers.go` - shared HTTP handlers.
- `api/web/index.go` - serverless web handler for Vercel-like platforms.
- `api/hello/index.go` - serverless API handler for Vercel-like platforms.
- `vercel.json` - rewrite `/` to `/api/web` for serverless deployment.

## Requirements

- Go 1.21+

## Run locally

```bash
go run ./cmd/server
```

By default the server listens on:

- Host: `0.0.0.0`
- Port: `8080`

Open the web page in your browser:

- `http://localhost:8080/`

Call the API:

```bash
curl "http://localhost:8080/api/hello"
curl "http://localhost:8080/api/hello?name=Pratik"
```

### Configure host/port

You can override the host and port with environment variables:

```bash
HOST=0.0.0.0 PORT=3000 go run ./cmd/server
```

## Deploy on a Vercel-like platform

This repo includes serverless handlers under `api/` and a rewrite rule so `/` is served by Go.

### Vercel example

1. Install the Vercel CLI (once):
   ```bash
   npm i -g vercel
   ```
2. Run locally with the Vercel dev server:
   ```bash
   vercel dev
   ```
3. Open:
   - `http://localhost:3000/`
   - `http://localhost:3000/api/hello`

### Deploy

```bash
vercel
```

For production:

```bash
vercel --prod
```

### How it works

- `api/web/index.go` serves the HTML page.
- `api/hello/index.go` serves the JSON API.
- `vercel.json` rewrites `/` to `/api/web` so the root URL renders HTML.

## Notes

- The local server is best for Docker-based or VM-based platforms.
- The `api/` functions are best for serverless platforms that map `/api/*` routes.
