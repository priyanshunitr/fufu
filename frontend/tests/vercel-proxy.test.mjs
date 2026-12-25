import assert from "node:assert/strict";
import test from "node:test";
import proxy from "../vercel/api/proxy.mjs";

const site = "https://example.test";
const url = site + "/api/v1/me/photos?test=1";

test("browser requests are restricted to the site and API routes", async (t) => {
  const network = t.mock.method(globalThis, "fetch", () => assert.fail("unexpected network request"));
  for (const headers of [{}, { origin: "https://other.test" }, { origin: "null" },
    { origin: site, "sec-fetch-site": "cross-site" }]) {
    const response = await proxy.fetch(new Request(url, { method: "POST", headers }));
    assert.equal(response.status, 403);
  }
  assert.equal((await proxy.fetch(new Request(site + "/api/proxy"))).status, 404);
  assert.equal((await proxy.fetch(new Request(site + "/health/ready", {
    method: "DELETE", headers: { origin: site },
  }))).status, 405);
  assert.equal(network.mock.callCount(), 0);
});

test("forwards a photo, query and session without unrelated cookies or caching", async (t) => {
  const body = new FormData();
  body.append("photo", new Blob(["example"], { type: "image/jpeg" }), "profile.jpg");
  const request = new Request(url, {
    method: "POST", body,
    headers: { origin: site, "x-csrf-token": "csrf", cookie: "other=private; fufu_session=abc" },
  });
  const expected = await request.clone().arrayBuffer();
  t.mock.method(globalThis, "fetch", async (target, init) => {
    assert.equal(target, "https://fufu-ofqd.onrender.com/api/v1/me/photos?test=1");
    assert.equal(init.headers.get("cookie"), "fufu_session=abc");
    assert.equal(init.headers.get("x-csrf-token"), "csrf");
    assert.equal(init.headers.get("content-type"), request.headers.get("content-type"));
    assert.deepEqual(init.body, expected);
    const headers = new Headers();
    headers.append("set-cookie", "fufu_session=xyz; Secure; HttpOnly; SameSite=Strict; Path=/");
    headers.append("set-cookie", "other=other");
    return new Response(null, { status: 204, headers });
  });
  const result = await proxy.fetch(request);
  assert.equal(result.status, 204);
  assert.match(result.headers.get("cache-control"), /no-store/);
  assert.deepEqual(result.headers.getSetCookie(), ["fufu_session=xyz; Secure; HttpOnly; SameSite=Strict; Path=/"]);
});
