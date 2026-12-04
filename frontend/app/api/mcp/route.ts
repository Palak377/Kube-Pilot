

const BACKEND = process.env.KUBEPILOT_BACKEND_URL || "http://127.0.0.1:8080";

async function proxy(request: Request) {
  try {
    const incoming = new URL(request.url);
    const target = `${BACKEND}/mcp${incoming.search}`;
    const headers = new Headers();
    for (const name of ["accept", "content-type", "mcp-session-id", "last-event-id"]) {
      const value = request.headers.get(name);
      if (value) headers.set(name, value);
    }
    const method = request.method;
    const body = method === "GET" || method === "HEAD" ? undefined : await request.arrayBuffer();
    const upstream = await fetch(target, { method, headers, body, cache: "no-store" });
    const responseHeaders = new Headers();
    for (const name of ["content-type", "mcp-session-id", "mcp-protocol-version", "cache-control"]) {
      const value = upstream.headers.get(name);
      if (value) responseHeaders.set(name, value);
    }
    return new Response(upstream.body, { status: upstream.status, headers: responseHeaders });
  } catch {
    return Response.json({ error: "Cannot reach KubePilot backend. Start the Go server on port 8080." }, { status: 502 });
  }
}

export const GET = proxy;
export const POST = proxy;
export const DELETE = proxy;
