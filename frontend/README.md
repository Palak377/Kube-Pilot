# KubePilot Frontend

Next.js dashboard for the local KubePilot Go backend.

## Requirements
- Node.js 20.9+
- KubePilot Go backend running at `http://127.0.0.1:8080`

## Run locally

1. Copy `.env.local.example` to `.env.local` (default URL works if backend is on port 8080).
2. Install dependencies and start Next.js:

```bash
npm install
npm run dev
```

3. Open http://localhost:3000.

Start the Go backend separately from the backend folder:

```bash
go run ./cmd/server
```

The frontend talks to Next.js route handlers (`/api/health` and `/api/mcp`). Those handlers proxy requests to the Go backend, so browser requests stay same-origin and do not require enabling browser CORS.

## Features
- Backend health indicator
- Pod inventory through the `list_pods` MCP tool
- AI pod analysis through `analyze_pod`
- MCP tool registry
- Responsive dark dashboard

## Notes
- The backend must have its required Gemini, Kubernetes, and MySQL configuration.
- This frontend does not replace or change your Kubernetes or MySQL setup.
- The MCP endpoint currently has no authentication. Keep the backend bound to localhost and do not expose port 8080 to the public internet.
