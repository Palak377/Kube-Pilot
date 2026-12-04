 # 🚀 KubePilot – AI-Powered Kubernetes Troubleshooting Assistant

An AI-powered Kubernetes monitoring and troubleshooting platform built using **Next.js, TypeScript, Go, Model Context Protocol (MCP), MySQL, Docker, and Kubernetes**.

**Status:** Locally running

## 📌 Overview

KubePilot is an AI-powered Kubernetes troubleshooting assistant designed to simplify cluster monitoring, error detection, and debugging.

Managing Kubernetes clusters can be challenging, especially when applications experience issues such as `CrashLoopBackOff`, `ImagePullBackOff`, failed deployments, or container failures.

KubePilot combines a web-based monitoring dashboard with a Go-based MCP server that exposes Kubernetes operations as tools for AI clients.

Users can inspect their clusters, retrieve pod logs, analyze Kubernetes events, view infrastructure history, and receive AI-assisted troubleshooting recommendations powered by Gemini AI.

## 🖼️ Dashboard & UI Showcase

### Cluster Overview
![Cluster Overview](./images/overview.png)

### Pod Inventory
![Pod Inventory](./images/podinventory.png)

### AI Pod Investigation
![AI Pod Investigation](./images/pod%20investigation.png)

### MCP Tool Registry
![MCP Tool Registry](./images/mcptools.png)

## 🎯 Problem Statement

Kubernetes developers often need to execute multiple CLI commands to identify and troubleshoot cluster problems.

For example:

```bash
kubectl get pods
kubectl describe pod <pod-name>
kubectl logs <pod-name>
kubectl get events
```

KubePilot brings these operations together through a centralized dashboard and AI-powered MCP integration.

## 🏗️ Workflow Architecture

```mermaid
flowchart TD
    A["User"] --> B["Next.js Dashboard"]
    A --> C["AI Client"]

    B --> D["Next.js API Proxy"]
    D --> E["Go MCP Server"]

    C --> F["MCP Client"]
    F --> E

    E --> G["Shared Go Services"]

    G --> H["Kubernetes Integration"]
    G --> I[("MySQL Database")]
    G --> J["Diagnostic Engine"]

    H --> K["Kubernetes API"]
    K --> L["Pods"]
    K --> M["Deployments"]
    K --> N["Nodes"]
    K --> O["Events and Logs"]

    J --> P["Gemini AI"]
    J --> Q["Troubleshooting Results"]

    Q --> E
    E --> D
    D --> B
```

### Architecture Explanation

1. **Frontend:** Next.js and TypeScript provide the monitoring dashboard and user interface.
2. **Next.js API Proxy:** Forwards frontend requests to the Go backend.
3. **Go MCP Server:** Exposes Kubernetes operations through the Model Context Protocol.
4. **MCP Client:** Allows compatible AI clients to communicate with the MCP server.
5. **Kubernetes Integration:** Uses Kubernetes client-go to retrieve cluster information.
6. **MySQL:** Persists restart observations, incidents, and infrastructure history.
7. **Diagnostic Engine:** Combines Kubernetes status, logs, events, and Gemini AI to generate troubleshooting insights.

## 🛠️ Tech Stack

| Technology | Purpose |
|---|---|
| Next.js | Frontend framework |
| TypeScript | Frontend programming language |
| Tailwind CSS | UI styling |
| Go (Golang) | Backend development |
| Model Context Protocol (MCP) | Standardized AI-tool integration |
| Gemini AI | AI-assisted diagnosis and root-cause analysis |
| MySQL | Persistent storage |
| Docker | Containerization |
| Kubernetes | Container orchestration |
| Kubernetes client-go | Kubernetes API integration |
| MCP Go SDK | MCP server implementation |
| Claude Desktop / MCP-compatible clients | AI client integration |

## ✨ Features

- [x] Kubernetes cluster monitoring
- [x] Pod status and health monitoring
- [x] Deployment monitoring
- [x] Container log retrieval
- [x] Previous crash log retrieval
- [x] Kubernetes event inspection
- [x] Go-based MCP server
- [x] 10 registered MCP tools
- [x] AI-powered troubleshooting with Gemini
- [x] Root-cause investigation
- [x] Troubleshooting recommendations
- [x] MySQL incident and restart history
- [x] Infrastructure history tracking
- [x] Next.js monitoring dashboard
- [x] Docker containerization
- [x] Kubernetes deployment manifests

### MCP Tools

KubePilot exposes the following tools:

| Tool | Description |
|---|---|
| `list_pods` | Lists Kubernetes pods |
| `describe_pod` | Retrieves pod details |
| `get_pod_logs` | Retrieves container logs |
| `get_previous_pod_logs` | Retrieves previous container logs |
| `get_cluster_events` | Retrieves Kubernetes events |
| `diagnose_pod` | Diagnoses pod health |
| `diagnose_deployment` | Diagnoses deployment health |
| `analyze_pod` | Performs AI-assisted pod analysis |
| `get_restart_history` | Retrieves pod restart history |
| `get_infrastructure_history` | Retrieves infrastructure history |

## ⚙️ Installation Requirements

Install the following tools before running the project:

| Tool | Purpose |
|---|---|
| Node.js (LTS) | Run Next.js |
| npm | Manage frontend dependencies |
| Go | Run the backend and MCP server |
| Git | Version control |
| Docker Desktop | Container runtime |
| kubectl | Manage Kubernetes resources |
| Minikube | Run a local Kubernetes cluster |
| MySQL | Relational database |
| VS Code | Development environment |

## 🚀 Getting Started

### 1. Clone the repository

```bash
git clone <your-github-repository-url>
cd Kube-Pilot
```

### 2. Start Kubernetes

Make sure Docker Desktop is running.

Start Minikube:

```bash
minikube start --driver=docker
```

Check cluster status:

```bash
kubectl get nodes
kubectl get pods -A
```

### 3. Configure the Backend

Navigate to the backend directory:

```bash
cd backend
go mod tidy
```

Create your `.env` file using `.env.example` as a reference.

Configure the required Gemini and MySQL environment variables. Keep credentials private and never commit your populated `.env` file.

Make sure MySQL is running and the configured database is accessible.

Start the backend:

```bash
go run ./cmd/server
```

Backend MCP endpoint:

```text
http://localhost:8080/mcp
```

Health endpoint:

```text
http://localhost:8080/healthz
```

### 4. Start the Frontend

Open another terminal:

```bash
cd frontend
npm install
npm run dev
```

Frontend runs at:

```text
http://localhost:3000
```

The frontend connects to the Go backend through its Next.js API proxy.

If required, configure the backend URL in the frontend environment:

```env
KUBEPILOT_BACKEND_URL=http://127.0.0.1:8080
```

### 5. Connect MCP Inspector

Start MCP Inspector:

```bash
npx @modelcontextprotocol/inspector
```

Connect it to the KubePilot MCP server using the Streamable HTTP transport and endpoint:

```text
http://localhost:8080/mcp
```

## 🔐 Security

KubePilot uses read-only Kubernetes operations by default.

- Kubernetes access is restricted through read-only RBAC permissions.
- Sensitive credentials must be stored in environment variables or Kubernetes Secrets.
- Sensitive logs and credentials should not be exposed to the AI model.
- Kubernetes configuration and API credentials must never be committed to the Git repository.

The MCP endpoint should not be exposed publicly without authentication and appropriate access controls.

## 🗺️ Development Roadmap

- [x] Phase 1: Project initialization
- [x] Phase 2: Go backend development
- [x] Phase 3: MCP server and custom tools
- [x] Phase 4: MCP Inspector integration
- [x] Phase 5: Kubernetes API integration
- [x] Phase 6: MySQL integration
- [x] Phase 7: Next.js dashboard
- [x] Phase 8: Gemini AI integration
- [x] Phase 9: Dockerization
- [x] Phase 10: Kubernetes deployment configuration


## 👨‍💻 Author

**Palak Shaw**

GitHub: [@Palak377](https://github.com/Palak377)

---

⭐ If you find this project interesting, consider starring the repository!
