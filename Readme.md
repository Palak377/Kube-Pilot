 🚀 KubePilot – AI-Powered Kubernetes Troubleshooting Assistant

> An AI-powered Kubernetes monitoring and troubleshooting platform built using Next.js, TypeScript, Go, MCP, MySQL, Docker and Kubernetes.

**Status:** ✅ Completed

## 📌 Overview

KubePilot is an AI-powered Kubernetes troubleshooting assistant designed to simplify cluster monitoring, error detection and debugging.

Managing Kubernetes clusters can be challenging, especially when applications experience issues such as `CrashLoopBackOff`, `ImagePullBackOff`, failed deployments or container failures.

KubePilot simplifies this process by combining a web-based monitoring dashboard with an MCP (Model Context Protocol) server that allows AI clients to interact with Kubernetes clusters through custom tools.

Users can inspect their clusters, retrieve pod logs, analyze Kubernetes events and receive AI-assisted troubleshooting recommendations powered by Gemini AI.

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

    B --> D["Go REST API"]
    C --> E["MCP Client"]

    E --> F["Go MCP Server"]
    D --> G["Shared Go Services"]
    F --> G

    G --> H["Kubernetes Integration"]
    G --> I[("MySQL Database")]

    H --> J["Kubernetes API"]
    J --> K["Pods"]
    J --> L["Deployments"]
    J --> M["Nodes"]
    J --> N["Events and Logs"]

    G --> O["Diagnostic Engine"]
    O --> P["Troubleshooting Results"]
    P --> B
    P --> F
```

### Architecture Explanation

1. **Frontend:** Next.js provides the monitoring dashboard and user interface.
2. **REST API:** The Go backend handles frontend requests and application logic.
3. **MCP Server:** Exposes Kubernetes operations as standardized MCP tools (`analyze_pod`, `describe_pod`, `diagnose_deployment`, `diagnose_pod`, `get_cluster_events`, `get_infrastructure_history`, `get_pod_logs`, `get_previous_pod_logs`, `get_restart_history`, `list_pods`).
4. **AI Client:** Connects to the MCP server and invokes tools based on user requests.
5. **Kubernetes Integration:** Communicates with Kubernetes clusters to retrieve information.
6. **MySQL:** Stores user information, registered clusters, incidents, restart observations and infrastructure history.
7. **Diagnostic Engine:** Analyzes Kubernetes status, logs and events alongside Gemini AI to identify root causes and troubleshooting recommendations.

## 🛠️ Tech Stack

| Technology | Purpose |
|---|---|
| Next.js | Frontend framework |
| TypeScript | Frontend programming language |
| Tailwind CSS | UI styling |
| Go (Golang) | Backend development |
| Model Context Protocol (MCP) | AI-tool integration |
| Gemini AI | AI-assisted pod diagnostics and root-cause analysis |
| MySQL | Relational database |
| Docker | Containerization |
| Kubernetes | Container orchestration |
| Kubernetes client-go | Kubernetes API integration |
| MCP Go SDK | MCP server implementation |
| Claude Desktop / MCP-compatible client | AI integration |

## ✨ Features

- [x] Kubernetes cluster monitoring
- [x] Pod status and health monitoring
- [x] Deployment monitoring
- [x] Container log and previous crash log retrieval
- [x] Kubernetes event inspection
- [x] MCP server implementation in Go with 10 registered tools
- [x] AI-powered troubleshooting with Gemini AI
- [x] Root-cause investigation
- [x] Troubleshooting recommendations
- [x] MySQL incident, restart and infrastructure history
- [x] Next.js monitoring dashboard
- [x] Docker containerization
- [x] Kubernetes deployment

## 📁 Project Structure

```text
kubepilot/
│
├── frontend/
│   └── Next.js + TypeScript application
│
├── backend/
│   ├── cmd/
│   ├── internal/
│   │   ├── api/
│   │   ├── mcp/
│   │   ├── kubernetes/
│   │   ├── diagnostics/
│   │   ├── database/
│   │   └── services/
│   ├── migrations/
│   └── go.mod
│
├── images/
│   ├── mcptools.png
│   ├── overview.png
│   ├── pod investigation.png
│   └── podinventory.png
│
├── infrastructure/
│   ├── docker/
│   └── kubernetes/
│
├── docker-compose.yml
└── README.md
```

## ⚙️ Installation Requirements

Install the following tools before running the project:

| Tool | Purpose |
|---|---|
| Node.js (LTS) | Run Next.js |
| npm | Manage frontend dependencies |
| Go | Develop the backend and MCP server |
| Git | Version control |
| Docker Desktop | Build and run containers |
| kubectl | Manage Kubernetes resources |
| Minikube | Run a local Kubernetes cluster |
| MySQL | Relational database |
| VS Code | Development environment |

## 🚀 Getting Started

### 1. Clone the repository

```bash
git clone <your-github-repository-url>
cd kubepilot
```

### 2. Setup Frontend

```bash
cd frontend
npm install
npm run dev
```

Frontend runs at:

```text
http://localhost:3000
```

### 3. Setup Backend

```bash
cd backend
go mod tidy
go run ./cmd/server
```

Backend runs at `http://localhost:8080`.

### 4. Start Kubernetes

After installing Docker Desktop, Minikube and kubectl:

```bash
minikube start --driver=docker
```

Check cluster status:

```bash
kubectl get nodes
kubectl get pods -A
```

### 5. Connect MCP Inspector

Start MCP Inspector:

```bash
npx @modelcontextprotocol/inspector
```

Connect it to the KubePilot MCP server using the configured transport and endpoint.

## 🔐 Security

KubePilot uses read-only Kubernetes operations by default.

Future cluster-modifying actions will require explicit authorization and confirmation.

Sensitive credentials and Kubernetes configuration must never be committed to the Git repository.

## 🗺️ Development Roadmap

- [x] Phase 1: Project initialization
- [x] Phase 2: Go backend and REST API
- [x] Phase 3: Go MCP server and custom tools
- [x] Phase 4: MCP Inspector integration
- [x] Phase 5: Kubernetes API integration
- [x] Phase 6: MySQL integration
- [x] Phase 7: Next.js dashboard
- [x] Phase 8: AI integration
- [x] Phase 9: Dockerization
- [x] Phase 10: Kubernetes deployment

## 👨‍💻 Author

**Palak Shaw**

GitHub: [@Palak377](https://github.com/Palak377)

---

⭐ If you find this project interesting, consider starring the repository!