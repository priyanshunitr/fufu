const upstream = "https://fufu-ofqd.onrender.com";

function error(status, message) {
  return Response.json({ error: { code: "proxy_error", message } }, {
    status,
    headers: { "Cache-Control": "no-store" },
  });
}

export default {
  async fetch(request) {
    const url = new URL(request.url);
    const health = ["/health/ready", "/health/live"].includes(url.pathname);
    if (!health && !url.pathname.startsWith("/api/v1/")) {
      return error(404, "Unknown route.");
    }
    const read = ["GET", "HEAD"].includes(request.method);
    if (!read && (health || !["POST", "PUT", "PATCH", "DELETE"].includes(request.method))) {
      return error(405, "Method not allowed.");
    }

    // Validate the browser origin here. Only forward the app's own cookie
    // and CSRF token to the fixed API, never Vercel cookies or proxy headers.
    const origin = request.headers.get("origin");
    const site = request.headers.get("sec-fetch-site");
    if (((origin !== null || !read) && origin !== url.origin) ||
        (site && site !== "same-origin" && site !== "none")) {
      return error(403, "Only same-origin requests are allowed.");
    }
    const headers = new Headers();
    for (const name of ["content-type", "x-csrf-token", "accept"]) {
      const value = request.headers.get(name);
      if (value) headers.set(name, value);
    }
    const session = request.headers.get("cookie")?.split(";")
      .map(part => part.trim()).find(part => part.startsWith("fufu_session="));
    if (session) headers.set("cookie", session);

    try {
      const result = await fetch(upstream + url.pathname + url.search, {
        method: request.method,
        headers,
        body: read ? undefined : await request.arrayBuffer(),
        redirect: "error",
        signal: request.signal,
      });
      const response = new Headers({ "Cache-Control": "private, no-store" });
      for (const name of ["content-type", "retry-after", "content-disposition"]) {
        const value = result.headers.get(name);
        if (value) response.set(name, value);
      }
      for (const cookie of result.headers.getSetCookie()) {
        if (cookie.startsWith("fufu_session=")) response.append("set-cookie", cookie);
      }
      return new Response(result.body, { status: result.status, headers: response });
    } catch {
      return error(502, "Could not reach the API. Please try again.");
    }
  },
};
