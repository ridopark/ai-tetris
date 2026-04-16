export const dynamic = "force-dynamic";
export const runtime = "nodejs";

const BACKEND_URL = process.env.BACKEND_URL || "http://localhost:8082";

export async function GET(request: Request) {
  const { searchParams } = new URL(request.url);
  const gameId = searchParams.get("gameId");

  if (!gameId) {
    return new Response("gameId required", { status: 400 });
  }

  const backendUrl = `${BACKEND_URL}/api/events?gameId=${encodeURIComponent(gameId)}`;

  const encoder = new TextEncoder();

  const stream = new TransformStream();
  const writer = stream.writable.getWriter();

  // Fetch backend SSE in background and pipe chunks to our stream
  (async () => {
    try {
      const res = await fetch(backendUrl, {
        headers: { Accept: "text/event-stream" },
        signal: request.signal,
      });

      if (!res.ok || !res.body) {
        await writer.write(encoder.encode("event: error\ndata: backend unavailable\n\n"));
        await writer.close();
        return;
      }

      const reader = res.body.getReader();

      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        await writer.write(value);
      }

      await writer.close();
    } catch {
      try { await writer.close(); } catch {}
    }
  })();

  return new Response(stream.readable, {
    headers: {
      "Content-Type": "text/event-stream",
      "Cache-Control": "no-cache, no-transform",
      Connection: "keep-alive",
      "X-Accel-Buffering": "no",
    },
  });
}
