# KubePilot Backend

KubePilot is a Kubernetes troubleshooting assistant. It exposes Kubernetes diagnostics through an MCP Streamable HTTP endpoint, uses Gemini to explain collected evidence, and stores restart/infrastructure observations in MySQL.

## Features

- List pods, describe pods, retrieve current/previous container logs, and inspect Kubernetes events.
- Diagnose pods, nodes, and deployments.
- Analyze pod failures with Gemini using current Kubernetes evidence and persisted history.
- Persist container restart observations, node boot-ID detections, and Kubernetes API availability transitions in MySQL.
- Correlate restart observations with nearby node and API signals without treating correlation as proof of causation.
- Redact common credential patterns and cap returned MCP log output.

## Requirements

- Go 1.27.4 (for local development)
- A reachable Kubernetes cluster and a kubeconfig with the required read permissions
- MySQL 8.x (or compatible MySQL server)
- Gemini API key

## Environment

Copy `.env.example` to `.env` and set real values. Never commit `.env` or share API keys/passwords.

Required variables:

| Variable | Description |
|---|---|
| `GEMINI_API_KEY` | Gemini API key |
| `MYSQL_HOST` | MySQL hostname; defaults to `127.0.0.1` |
| `MYSQL_PORT` | MySQL port; defaults to `3306` |
| `MYSQL_USER` | MySQL username; defaults to `root` |
| `MYSQL_PASSWORD` | MySQL password |
| `MYSQL_DATABASE` | Database name; defaults to `kubepilot` |

`GEMINI_MODEL` and `GEMINI_FALLBACK_MODELS` are optional model settings. The application creates its three history tables automatically at startup.

## Run locally

From the backend root:

```bash
go mod download
go test ./...
go vet ./...
go run ./cmd/server
```

The MCP endpoint is `http://localhost:8080/mcp`.

## Docker build

```bash
docker build -t kubepilot-backend:latest .
```

The container needs access to both MySQL and the Kubernetes cluster. Mount a valid kubeconfig at `/home/kubepilot/.kube/config` (or configure `KUBECONFIG`) and supply the environment variables securely at runtime. Do not bake `.env`, kubeconfig files, or credentials into the image.

Example local run (adjust the MySQL host so it is reachable from the container):

```bash
docker run --rm -p 8080:8080 \
  -e GEMINI_API_KEY="$GEMINI_API_KEY" \
  -e MYSQL_HOST=host.docker.internal \
  -e MYSQL_PORT=3306 \
  -e MYSQL_USER=kubepilot \
  -e MYSQL_PASSWORD="$MYSQL_PASSWORD" \
  -e MYSQL_DATABASE=kubepilot \
  -v "$HOME/.kube:/home/kubepilot/.kube:ro" \
  kubepilot-backend:latest
```

The example is for local Docker testing only. A production deployment should use the platform's secret manager and an appropriately scoped Kubernetes identity rather than a developer kubeconfig.

## MCP tools

The server registers tools for pod listing, pod description, current and previous logs, events, pod/node/deployment diagnosis, AI pod analysis, restart history, and infrastructure history. Tool names and input schemas are exposed by the MCP server.

## Data and diagnostic limitations

- Restart observations begin when the collector starts; the first observation is a baseline.
- If multiple restarts occur between polls, the count delta is known but exact individual restart times are not.
- Kubernetes exposes the latest recorded container termination, not a complete historical list.
- Node boot-ID observation time is detection time, not necessarily the actual boot time.
- Kubernetes events can expire or aggregate occurrences.
- Temporal correlation is not proof of causation.
- Gemini output is an evidence-based explanation, not an automated repair. KubePilot does not execute mutating Kubernetes commands.
