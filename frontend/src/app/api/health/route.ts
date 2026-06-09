export async function GET() {
  const apiUrl = process.env.API_INTERNAL_URL ?? "http://backend:8081";

  let apiStatus = "unknown";
  try {
    const res = await fetch(`${apiUrl}/health`, { cache: "no-store" });
    apiStatus = res.ok ? "ok" : `error:${res.status}`;
  } catch {
    apiStatus = "unreachable";
  }

  const healthy = apiStatus === "ok";

  return Response.json(
    {
      status: healthy ? "ok" : "degraded",
      services: {
        frontend: "ok",
        backend: apiStatus,
      },
    },
    { status: healthy ? 200 : 503 },
  );
}
