import { Elysia } from "elysia";

const port = Number(Bun.env.PORT ?? 3000);
const fleetServiceURL = (Bun.env.FLEET_SERVICE_URL ?? "http://api-fleet.test").replace(/\/$/, "");
const corsHeaders = {
  "access-control-allow-origin": "*",
  "access-control-allow-methods": "GET, POST, PUT, DELETE, OPTIONS",
  "access-control-allow-headers": "Content-Type, Authorization",
};

async function proxyFleet(request: Request): Promise<Response> {
  const incomingURL = new URL(request.url);
  const headers = new Headers(request.headers);
  headers.delete("host");
  headers.delete("connection");
  headers.delete("content-length");

  try {
    const upstream = await fetch(`${fleetServiceURL}${incomingURL.pathname}${incomingURL.search}`, {
      method: request.method,
      headers,
      body: request.method === "GET" || request.method === "HEAD" ? undefined : await request.arrayBuffer(),
    });
    const responseHeaders = new Headers(upstream.headers);
    for (const [name, value] of Object.entries(corsHeaders)) {
      responseHeaders.set(name, value);
    }
    return new Response(upstream.body, {
      status: upstream.status,
      headers: responseHeaders,
    });
  } catch (error) {
    console.error("Fleet service proxy request failed:", error);
    return Response.json({ error: "fleet service is unavailable" }, {
      status: 502,
      headers: corsHeaders,
    });
  }
}

const app = new Elysia()
  .onRequest(({ set }) => {
    Object.assign(set.headers, corsHeaders);
  })
  .get("/health", () => ({ status: "ok" }))
  .options("/api/v1/*", () => new Response(null, { status: 204, headers: corsHeaders }))
  .all("/api/v1/*", ({ request }) => proxyFleet(request))
  .listen(port);

console.log(`Gateway listening at http://${app.server?.hostname}:${app.server?.port}`);
