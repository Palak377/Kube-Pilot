
export async function GET() {
  try {
    const response = await fetch(`${process.env.KUBEPILOT_BACKEND_URL || "http://127.0.0.1:8080"}/healthz`, { cache: "no-store" });
    return new Response(response.ok ? "ok" : "backend unhealthy", { status: response.ok ? 200 : 503 });
  } catch {
    return new Response("backend unavailable", { status: 503 });
  }
}
