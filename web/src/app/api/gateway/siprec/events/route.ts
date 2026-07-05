export const dynamic = "force-dynamic";

export async function GET(request: Request) {
  const { searchParams } = new URL(request.url);
  const callId = searchParams.get("call_id");
  const token = searchParams.get("token");

  if (!callId) {
    return new Response(JSON.stringify({ error: "call_id required" }), {
      status: 400,
    });
  }

  const baseUrl =
    process.env.API_VOICE_GATEWAY_URL || "http://localhost:8080";
  const params = new URLSearchParams({ call_id: callId });
  if (token) params.set("token", token);

  const upstream = await fetch(
    `${baseUrl}/v1/gateway/siprec/events?${params}`,
    {
      headers: { Accept: "text/event-stream" },
      signal: request.signal,
    },
  );

  if (!upstream.ok) {
    return new Response(upstream.body, { status: upstream.status });
  }

  return new Response(upstream.body, {
    headers: {
      "Content-Type": "text/event-stream",
      "Cache-Control": "no-cache, no-transform",
      Connection: "keep-alive",
      "X-Accel-Buffering": "no",
    },
  });
}
