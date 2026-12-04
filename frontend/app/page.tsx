"use client";

import { FormEvent, useCallback, useEffect, useMemo, useState } from "react";

type Tool = { name: string; description?: string; inputSchema?: Record<string, unknown> };
type Pod = { name: string; namespace: string; status: string; node?: string; ip?: string };
type OutputBlock = { type?: string; text?: string; [key: string]: unknown };

const API = "/api/mcp";

async function mcpRequest(method: string, params?: unknown, sessionId?: string) {
  const response = await fetch(API, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Accept: "application/json, text/event-stream",
      ...(sessionId ? { "Mcp-Session-Id": sessionId } : {}),
    },
    body: JSON.stringify({ jsonrpc: "2.0", id: crypto.randomUUID(), method, params: params ?? {} }),
  });
  const nextSession = response.headers.get("Mcp-Session-Id") || sessionId;
  const raw = await response.text();
  if (!response.ok) throw new Error(raw || `Backend returned HTTP ${response.status}`);
  let payload: any;

if (raw.includes("data:")) {
  // Parse Server-Sent Events (SSE)
  const events = raw.split(/\r?\n\r?\n/);

  const messages = events
    .map((event) => {
      const data = event
        .split(/\r?\n/)
        .filter((line) => line.startsWith("data:"))
        .map((line) => line.slice(5).trim())
        .join("\n");

      if (!data || data === "[DONE]") return null;

      try {
        return JSON.parse(data);
      } catch {
        return null;
      }
    })
    .filter(Boolean);

  if (messages.length === 0) {
    throw new Error("No valid JSON-RPC response received from MCP server.");
  }

  payload = messages[messages.length - 1];
} else {
  payload = JSON.parse(raw);
}
  if (payload.error) throw new Error(payload.error.message || "MCP request failed");
  return { result: payload.result, sessionId: nextSession };
}

function unwrap(result: any): any {
  if (result?.structuredContent !== undefined) return result.structuredContent;
  const texts = (result?.content ?? []).filter((item: OutputBlock) => item.type === "text").map((item: OutputBlock) => item.text ?? "");
  if (texts.length === 1) {
    try { return JSON.parse(texts[0]); } catch { return texts[0]; }
  }
  return texts.length ? texts.join("\n\n") : result;
}

function pretty(value: unknown) {
  return typeof value === "string" ? value : JSON.stringify(value, null, 2);
}

export default function Home() {
  const [session, setSession] = useState<string>();
  const [tools, setTools] = useState<Tool[]>([]);
  const [pods, setPods] = useState<Pod[]>([]);
  const [backend, setBackend] = useState<"checking" | "online" | "offline">("checking");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [namespace, setNamespace] = useState("");
  const [podName, setPodName] = useState("");
  const [result, setResult] = useState("");
  const [active, setActive] = useState("overview");

  const connect = useCallback(async () => {
    setBusy(true);
    setError("");
    try {
      const health = await fetch("/api/health", { cache: "no-store" });
      if (!health.ok) throw new Error("Backend health check failed");
      setBackend("online");
      const init = await mcpRequest("initialize", {
        protocolVersion: "2025-03-26",
        capabilities: {},
        clientInfo: { name: "kubepilot-dashboard", version: "1.0.0" },
      });
      const sid = init.sessionId;
      setSession(sid);
      await fetch(API, {
        method: "POST",
        headers: { "Content-Type": "application/json", Accept: "application/json, text/event-stream", ...(sid ? { "Mcp-Session-Id": sid } : {}) },
        body: JSON.stringify({ jsonrpc: "2.0", method: "notifications/initialized" }),
      });
      const listed = await mcpRequest("tools/list", {}, sid);
      setTools(listed.result?.tools ?? []);
      const podResult = await mcpRequest("tools/call", { name: "list_pods", arguments: { namespace: "" } }, sid);
      const data = unwrap(podResult.result);
      setPods(Array.isArray(data) ? data : []);
    } catch (e) {
      setBackend("offline");
      setError(e instanceof Error ? e.message : "Unable to connect to KubePilot");
    } finally {
      setBusy(false);
    }
  }, []);

  useEffect(() => { void connect(); }, [connect]);

  const runTool = async (name: string, args: Record<string, unknown>) => {
    setBusy(true); setError(""); setResult("");
    try {
      let sid = session;
      if (!sid) {
        const init = await mcpRequest("initialize", { protocolVersion: "2025-03-26", capabilities: {}, clientInfo: { name: "kubepilot-dashboard", version: "1.0.0" } });
        sid = init.sessionId;
        setSession(sid);
      }
      const called = await mcpRequest("tools/call", { name, arguments: args }, sid);
      setResult(pretty(unwrap(called.result)));
      if (name === "list_pods") {
        const data = unwrap(called.result);
        setPods(Array.isArray(data) ? data : []);
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : "Tool call failed");
    } finally { setBusy(false); }
  };

  const selectedPod = useMemo(() => pods.find((pod) => pod.name === podName), [pods, podName]);
  const runPodAction = (tool: string) => {
    if (!podName.trim() || !namespace.trim()) { setError("Enter both a pod name and namespace."); return; }
    void runTool(tool, { pod_name: podName.trim(), namespace: namespace.trim() });
  };

  const submitAnalyze = (event: FormEvent) => { event.preventDefault(); runPodAction("analyze_pod"); };
  const nav = [
    { id: "overview", label: "Overview", icon: "◫" },
    { id: "pods", label: "Pods", icon: "▦" },
    { id: "diagnostics", label: "AI diagnostics", icon: "✳" },
    { id: "tools", label: "MCP tools", icon: "⌘" },
  ];

  return (
    <main className="shell">
      <aside className="sidebar">
        <div className="brand"><div className="brand-mark">K</div><div><strong>KubePilot</strong><span>CLUSTER INTELLIGENCE</span></div></div>
        <div className="side-label">WORKSPACE</div>
        <nav>{nav.map((item) => <button key={item.id} onClick={() => setActive(item.id)} className={`nav-item ${active === item.id ? "active" : ""}`}><span className="nav-icon">{item.icon}</span>{item.label}</button>)}</nav>
        <div className="sidebar-bottom"><div className="cluster-mini"><span className={`status-dot ${backend === "online" ? "green" : backend === "offline" ? "red" : ""}`} /><div><b>Local cluster</b><small>{backend === "online" ? "Connected" : backend === "offline" ? "Disconnected" : "Connecting..."}</small></div></div><small className="version">KUBEPILOT · LOCAL EDITION</small></div>
      </aside>

      <section className="main-area">
        <header className="topbar"><div className="breadcrumb">Workspace <span>/</span> <b>{nav.find((item) => item.id === active)?.label}</b></div><div className="top-actions"><span className="local-tag"><span className="status-dot green" /> LOCAL ENVIRONMENT</span><button className="icon-button" onClick={() => void connect()} title="Reconnect" aria-label="Reconnect">↻</button><div className="avatar">KP</div></div></header>
        <div className="content">
          <div className="page-heading"><div><div className="eyebrow">KUBERNETES OPERATIONS</div><h1>{active === "overview" ? "Cluster overview" : nav.find((item) => item.id === active)?.label}</h1><p>Observe your cluster, investigate incidents, and get AI-assisted troubleshooting.</p></div><button className="primary-button" onClick={() => void connect()} disabled={busy}>{busy ? <><span className="spinner" /> Connecting</> : "↻  Refresh cluster"}</button></div>

          {error && <div className="alert"><span>!</span><div><b>Connection / request issue</b><p>{error}</p><small>Check that your Go backend is running on localhost:8080.</small></div><button onClick={() => setError("")}>×</button></div>}

          <div className="stat-grid">
            <article className="stat-card"><div className="stat-top"><span>Backend status</span><span className="stat-icon">⌁</span></div><div className="stat-value status-value"><i className={`status-dot ${backend === "online" ? "green" : backend === "offline" ? "red" : ""}`} />{backend === "online" ? "Online" : backend === "offline" ? "Offline" : "Checking"}</div><div className="stat-foot">Go API · localhost:8080</div></article>
            <article className="stat-card"><div className="stat-top"><span>Visible pods</span><span className="stat-icon">▦</span></div><div className="stat-value">{pods.length}</div><div className="stat-foot">Across accessible namespaces</div></article>
            <article className="stat-card"><div className="stat-top"><span>Available MCP tools</span><span className="stat-icon">⌘</span></div><div className="stat-value">{tools.length}</div><div className="stat-foot">Registered troubleshooting tools</div></article>
            <article className="stat-card"><div className="stat-top"><span>Healthy pods</span><span className="stat-icon">✓</span></div><div className="stat-value">{pods.filter((pod) => pod.status === "Running").length}</div><div className="stat-foot">Phase reported as Running</div></article>
          </div>

          {(active === "overview" || active === "pods") && <section className="panel"><div className="panel-heading"><div><h2>Pod inventory</h2><p>Live pod information retrieved from your Kubernetes cluster.</p></div><button className="subtle-button" onClick={() => void runTool("list_pods", { namespace: "" })} disabled={busy}>Refresh pods ↻</button></div>
            {pods.length ? <div className="table-wrap"><table><thead><tr><th>POD</th><th>NAMESPACE</th><th>STATUS</th><th>NODE</th><th>IP ADDRESS</th><th /></tr></thead><tbody>{pods.map((pod) => <tr key={`${pod.namespace}/${pod.name}`}><td className="pod-name">{pod.name}</td><td>{pod.namespace}</td><td><span className={`pill ${pod.status === "Running" ? "pill-green" : "pill-amber"}`}><i />{pod.status}</span></td><td>{pod.node || "—"}</td><td className="mono">{pod.ip || "—"}</td><td><button className="text-action" onClick={() => { setPodName(pod.name); setNamespace(pod.namespace); setActive("diagnostics"); }}>Investigate →</button></td></tr>)}</tbody></table></div> : <div className="empty-state"><div className="empty-icon">▦</div><b>{backend === "online" ? "No pods returned" : "Waiting for backend connection"}</b><p>{backend === "online" ? "Try refreshing the pod inventory." : "Start your Go backend to load cluster information."}</p><button className="subtle-button" onClick={() => void connect()}>Try again</button></div>}
          </section>}

          {(active === "overview" || active === "diagnostics") && <section className="panel diagnosis-panel"><div className="panel-heading"><div><h2>AI pod investigation</h2><p>Analyze pod state, events, and container logs with Gemini.</p></div><span className="ai-chip">✳ GEMINI AI</span></div>
            <form className="diagnosis-form" onSubmit={submitAnalyze}><label>Namespace<input value={namespace} onChange={(e) => setNamespace(e.target.value)} placeholder="default" required /></label><label>Pod name<input list="pod-options" value={podName} onChange={(e) => setPodName(e.target.value)} placeholder="e.g. api-server-..." required /><datalist id="pod-options">{pods.map((pod) => <option key={`${pod.namespace}/${pod.name}`} value={pod.name} />)}</datalist></label><button className="primary-button" type="submit" disabled={busy}>✳  Analyze pod</button></form>
            {selectedPod && <div className="selected-hint">Selected: {selectedPod.namespace}/{selectedPod.name} · {selectedPod.status}</div>}
          </section>}

          {(active === "overview" || active === "tools") && <section className="panel"><div className="panel-heading"><div><h2>MCP tool registry</h2><p>Tools exposed by the KubePilot Model Context Protocol server.</p></div><span className="count-chip">{tools.length} TOOLS</span></div><div className="tool-grid">{tools.map((tool) => <article className="tool-card" key={tool.name}><div className="tool-symbol">⌘</div><div><b>{tool.name}</b><p>{tool.description || "Kubernetes troubleshooting tool"}</p></div></article>)}{!tools.length && <div className="empty-inline">MCP tools will appear after the backend connects.</div>}</div></section>}

          {result && <section className="panel result-panel"><div className="panel-heading"><div><h2>Investigation result</h2><p>Response returned by the KubePilot MCP server.</p></div><button className="subtle-button" onClick={() => setResult("")}>Clear</button></div><pre>{result}</pre></section>}
          <footer> KubePilot <span>·</span> Local development <span>·</span> Read-only cluster diagnostics</footer>
        </div>
      </section>
    </main>
  );
}
