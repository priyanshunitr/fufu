import assert from "node:assert/strict";
import { after, before, test } from "node:test";
import { chromium } from "playwright-core";
import { createServer } from "vite";

let server, browser, origin;
before(async () => {
  // Fail closed even if a request escapes the browser mocks.
  process.env.FUFU_WEB_PROXY = "http://127.0.0.1:1";
  server = await createServer({
    cacheDir: "node_modules/.vite-discover-tests",
    server: { port: 5173, strictPort: false, hmr: false },
  });
  await server.listen();
  origin = new URL(server.resolvedUrls.local[0]).origin;
  browser = await chromium.launch({ channel: "chrome" });
});
after(async () => {
  await browser?.close();
  await server?.close();
});

const people = Array.from({ length: 5 }, (_, i) => ({
  id: String(i + 1),
  display_name: `Person ${i + 1}`,
  age: 23,
  bio: "A test profile",
  prompt: "Ask me about music",
  intention: "relationship",
  photos: [`first-${i}`, `second-${i}`],
  interests: ["Music"],
  shared_interests: [],
  shared_communities: [],
}));

async function discover(t, save = async () => 200, touch = false) {
  const page = await browser.newPage({
    viewport: { width: touch ? 390 : 1000, height: 880 },
    hasTouch: touch,
    serviceWorkers: "block",
  });
  page.setDefaultTimeout(5000);
  const errors = [];
  const actions = [];
  const saved = new Set();
  page.on("pageerror", (error) => errors.push(error.message));
  page.on("console", (msg) => {
    if (msg.text().startsWith("Could not complete swipe"))
      errors.push(msg.text());
  });
  t.after(async () => {
    await page.close();
    assert.deepEqual(errors, []);
  });
  await page.route("**/*", async (route) => {
    const request = route.request();
    const url = new URL(request.url());
    if (url.origin !== origin) return route.abort();
    if (!url.pathname.startsWith("/api/")) return route.continue();
    const path = url.pathname.replace(/^\/api\/v1/, "");
    if (path.startsWith("/media/"))
      return route.fulfill({
        contentType: "image/svg+xml",
        body: '<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100"/>',
      });
    if (path === "/dating-actions" && request.method() === "POST") {
      const body = request.postDataJSON();
      actions.push(body);
      const status = await save(actions.length);
      if (status === 200) saved.add(body.target_id);
      return route.fulfill({ status, json: { match_id: null } });
    }
    if (path === "/me/passes" && request.method() === "DELETE") {
      for (const { target_id, action } of actions)
        if (action === "pass") saved.delete(target_id);
      return route.fulfill({ status: 204 });
    }
    const json =
      {
        "/me": { id: "me", onboarded: true, csrf_token: "test" },
        "/me/photos": { items: [{ id: "mine" }] },
        "/me/dating-profile": {
          ...people[0],
          min_age: 18,
          max_age: 40,
          gender: "woman",
          interested_in: ["man"],
        },
        "/discovery": { items: people.filter((p) => !saved.has(p.id)) },
        "/matches": { items: [] },
        "/me/likes": { items: [], next_cursor: null },
        "/communities": { items: [] },
      }[path] ?? people.find((p) => path === "/dating-profiles/" + p.id);
    if (!json) {
      errors.push("Unexpected API call " + path);
      return route.abort();
    }
    return route.fulfill({ json });
  });
  const ready = async (id) => {
    for (const label of ["Pass on", "Like"]) {
      await page
        .locator(`button[aria-label="${label} Person ${id}"]:enabled`)
        .waitFor();
    }
  };
  const drag = async (dx, y = 300, release = true) => {
    await page.mouse.move(500, y);
    await page.mouse.down();
    await page.mouse.move(500 + dx, y, { steps: 12 });
    if (release) await page.mouse.up();
  };
  // The first navigation includes Vite's cold dependency optimization.
  await page.goto(origin, { timeout: 30000 });
  await page.waitForURL(origin + "/discover");
  await ready(1);
  return { page, actions, ready, drag };
}

async function mockLikes(
  page,
  { received = false, mutual = false, existing = 1 } = {},
) {
  const person = {
    ...people[0],
    photo_id: "first-0",
    conversation_id: received || mutual ? "thread" : null,
  };
  let undone = false;
  const messages = [];
  const add = (body, mine) =>
    messages.unshift({
      id: String(messages.length + 1),
      sequence: String(messages.length + 1),
      body,
      mine,
      created_at: new Date().toISOString(),
    });
  if (received) add("Hello from Person 1", false);
  await page.route("**/api/v1/**", async (route) => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.slice("/api/v1".length);
    const ok = (json) => route.fulfill({ json });
    if (path === "/dating-profiles/1") {
      return ok({
        ...people[0],
        pending_like: !received && !undone && !person.conversation_id,
      });
    }
    if (path === "/me/likes") {
      const filter = url.searchParams.get("filter");
      const group = mutual ? "matches" : received ? "received" : "sent";
      return ok({
        items: [
          ...(filter === group && !undone ? [person] : []),
          ...(filter === "sent"
            ? people.slice(1, existing).map((p) => ({
                ...p,
                photo_id: p.photos[0],
                conversation_id: null,
              }))
            : []),
        ],
        next_cursor: null,
      });
    }
    if (path === "/me/likes/1" && request.method() === "DELETE") {
      undone = true;
      return route.fulfill({ status: 204 });
    }
    if (path === "/me/likes/1/message" && request.method() === "POST") {
      add(request.postDataJSON().body, true);
      person.conversation_id = "thread";
      return ok({ id: "1", match_id: "thread" });
    }
    if (
      path === "/dating-actions" &&
      request.postDataJSON().action === "like"
    ) {
      mutual = true;
      return ok({ match_id: "thread" });
    }
    if (path === "/matches/thread/messages") {
      if (request.method() === "POST") {
        add(request.postDataJSON().body, true);
        return ok({ id: messages[0].id });
      }
      return ok({ items: messages, next_cursor: null });
    }
    if (path === "/matches/thread/read") return route.fulfill({ status: 204 });
    if (path === "/matches/thread" || path === "/matches") {
      if (!person.conversation_id && path === "/matches")
        return ok({ items: [], next_cursor: null });
      const match = {
        id: "thread",
        user_id: person.id,
        display_name: person.display_name,
        created_at: new Date().toISOString(),
        status: "active",
        mutual,
        phase:
          mutual ||
          (messages.some((m) => m.mine) && messages.some((m) => !m.mine))
            ? "open"
            : received
              ? "reply"
              : "waiting",
        last_message: messages[0]?.body,
      };
      return ok(
        path === "/matches" ? { items: [match], next_cursor: null } : match,
      );
    }
    return route.fallback();
  });
  return {
    messages,
    likeBack: () => {
      mutual = true;
    },
  };
}

test("Chats shows three existing likes before any match and moves a sent introduction into Messages", async (t) => {
  const { page, actions } = await discover(t, undefined, true);
  const { messages } = await mockLikes(page, { existing: 3 });
  await page.getByText("Chats", { exact: true }).click();
  await page.getByText("People you liked", { exact: true }).waitFor();
  const profiles = page.getByRole("button", {
    name: /View Person \d's profile/,
  });
  assert.equal(await profiles.count(), 3);
  assert.equal(await page.getByText("Start a conversation").count(), 0);
  await page.reload();
  await page.getByLabel("View Person 1's profile").click();
  await page.getByText("A test profile").waitFor();
  await page.getByRole("button", { name: "Message", exact: true }).click();
  await page
    .getByLabel("Introduction", { exact: true })
    .fill("Hello from Chats");
  await page.getByRole("button", { name: "Send introduction" }).click();
  await page.getByText(/Introduction sent/).waitFor();
  assert.equal(await page.getByLabel("Send message").count(), 0);
  await page.getByLabel("Back", { exact: true }).click();
  await page.waitForURL(origin + "/chats");
  await page.getByLabel("Open conversation with Person 1").waitFor();
  await page
    .getByLabel("View Person 1's profile")
    .waitFor({ state: "detached" });
  assert.equal(await profiles.count(), 2);
  await page.getByLabel("Open conversation with Person 1").click();
  await page.getByText(/Introduction sent/).waitFor();
  assert.equal(messages.length, 1);
  assert.deepEqual(actions, []);
});

test("Chats paginates and searches older likes without duplicating conversations", async (t) => {
  const { page } = await discover(t);
  await page.route("**/api/v1/me/likes?*", async (route) => {
    const params = new URL(route.request().url()).searchParams;
    if (params.get("filter") !== "sent") return route.abort();
    const more = params.get("cursor") === "older";
    const profile = people[more ? 1 : 0];
    await route.fulfill({
      json: {
        items: [
          {
            ...profile,
            photo_id: profile.photos[0],
            conversation_id: more ? null : "older-thread",
          },
        ],
        next_cursor: more ? null : "older",
      },
    });
  });
  await page.getByText("Chats", { exact: true }).click();
  await page.getByText("More liked profiles").click();
  await page.getByLabel("Message Person 2").waitFor();
  assert.equal(await page.getByLabel("Message Person 1").count(), 0);
  const search = page.getByLabel("Search likes and conversations");
  await search.fill("someone else");
  await page.getByText(/No likes or conversations found/).waitFor();
  await search.fill("person 2");
  await page.getByLabel("Message Person 2").click();
  await page.getByLabel("Introduction", { exact: true }).waitFor();
  await page.getByLabel("Cancel introduction").click();
});

test("Likes sends one introduction, waits for a reply and reopens the composer", async (t) => {
  const { page, ready } = await discover(t);
  await page.getByLabel("Like Person 1").click();
  await ready(2);
  const { messages } = await mockLikes(page);
  await page.getByText("Likes", { exact: true }).click();
  await page.getByRole("button", { name: "Message", exact: true }).click();
  await page.getByLabel("Introduction", { exact: true }).fill("First hello");
  await page.getByRole("button", { name: "Send introduction" }).click();
  await page.getByText(/Introduction sent/).waitFor();
  assert.equal(await page.getByLabel("Send message").count(), 0);
  assert.deepEqual(
    messages.map((m) => m.body),
    ["First hello"],
  );
  messages.unshift({
    id: "2",
    sequence: "2",
    body: "Hi back",
    mine: false,
    created_at: new Date().toISOString(),
  });
  await page.reload();
  await page.getByLabel("Message", { exact: true }).fill("Next message");
  await page.getByLabel("Send message", { exact: true }).click();
  await page.getByText("Next message", { exact: true }).waitFor();
  assert.equal(messages.length, 3);
});

test("a like back unlocks follow-ups without a written reply or a reload", async (t) => {
  const { page } = await discover(t);
  const { messages, likeBack } = await mockLikes(page);
  await page.getByText("Chats", { exact: true }).click();
  await page.getByLabel("Message Person 1").click();
  await page.getByLabel("Introduction", { exact: true }).fill("First hello");
  await page.getByRole("button", { name: "Send introduction" }).click();
  await page.getByText(/Introduction sent.*reply or like you back/).waitFor();
  assert.equal(await page.getByLabel("Send message").count(), 0);
  likeBack();
  await page.getByText(/You matched on/).waitFor({ timeout: 12000 });
  await page.getByLabel("Message", { exact: true }).fill("Second hello");
  await page.getByLabel("Send message", { exact: true }).click();
  await page.getByText("Second hello", { exact: true }).waitFor();
  assert.deepEqual(
    messages.map((m) => m.mine),
    [true, true],
  );
});

test("a mutual match starts with an unrestricted composer", async (t) => {
  const { page } = await discover(t);
  const { messages } = await mockLikes(page, { mutual: true });
  await page.getByText("Likes", { exact: true }).click();
  await page.getByRole("tab", { name: "Matches" }).click();
  await page.getByRole("button", { name: "Open chat" }).click();
  await page.getByText(/You matched! Send a message/).waitFor();
  for (const text of ["Hi there", "How are you?"]) {
    await page.getByLabel("Message", { exact: true }).fill(text);
    await page.getByLabel("Send message", { exact: true }).click();
    await page.getByText(text, { exact: true }).waitFor();
  }
  assert.equal(messages.length, 2);
});

test("received introductions can be answered without liking back", async (t) => {
  const { page, actions } = await discover(t);
  const { messages } = await mockLikes(page, { received: true });
  await page.getByText("Likes", { exact: true }).click();
  await page.getByRole("tab", { name: "Received" }).click();
  await page.getByRole("button", { name: "Open chat" }).click();
  await page.getByText(/Reply or like them back/).waitFor();
  await page.getByLabel("Message", { exact: true }).fill("My reply");
  await page.getByLabel("Send message", { exact: true }).click();
  await page.getByText("My reply", { exact: true }).waitFor();
  assert.equal(messages.length, 2);
  assert.deepEqual(actions, []);
  await page.getByLabel("Back", { exact: true }).click();
  await page.getByRole("button", { name: "Like back" }).click();
  await page.getByText(/You matched on/).waitFor();
  await page.getByLabel("Back", { exact: true }).click();
  await page.getByRole("tab", { name: "Matches" }).click();
  await page.getByRole("button", { name: "Open chat" }).waitFor();
});

test("sent likes open the profile and can be undone before messaging", async (t) => {
  const { page } = await discover(t);
  await mockLikes(page);
  await page.getByText("Likes", { exact: true }).click();
  await page.getByLabel("View Person 1's profile").click();
  await page.waitForURL(origin + "/dating-profile/1");
  await page.goBack();
  await page.getByRole("button", { name: "Undo like" }).click();
  await page
    .getByText("People you like in Discover will appear here.")
    .waitFor();
});

test("left, partial, right and another left swipe advance exactly once per decision", async (t) => {
  const { actions, drag, ready, page } = await discover(t);
  await drag(-180);
  await ready(2);
  await drag(60);
  await ready(2);
  assert.equal(await page.getByLabel("Person 2, photo 1").count(), 1);
  await page.getByLabel("Next photo").click();
  await page.getByLabel("Person 2, photo 2").waitFor();
  await drag(190);
  await ready(3);
  await drag(-180);
  await ready(4);
  await page.getByLabel("Reconsider passed profiles").click({ trial: true });
  assert.deepEqual(actions, [
    { target_id: "1", action: "pass" },
    { target_id: "2", action: "like" },
    { target_id: "3", action: "pass" },
  ]);
});

test("a cancelled drag does not save, and both decision buttons remain usable", async (t) => {
  const { page, actions, ready, drag } = await discover(t);
  await drag(175, 300, false);
  await page.evaluate(() => window.dispatchEvent(new Event("blur")));
  await page.mouse.up();
  await page.getByLabel("Pass on Person 1").click();
  await ready(2);
  await page.getByLabel("Like Person 2").click();
  await ready(3);
  await page.getByLabel("Reconsider passed profiles").click({ trial: true });
  assert.deepEqual(actions, [
    { target_id: "1", action: "pass" },
    { target_id: "2", action: "like" },
  ]);
});

async function touchDrag(page) {
  const session = await page.context().newCDPSession(page);
  const touch = (type, x) =>
    session.send("Input.dispatchTouchEvent", {
      type,
      touchPoints: x == null ? [] : [x],
    });
  return async (dx, dy, end = "touchEnd") => {
    const point = (step) => ({
      x: 195 + (dx * step) / 10,
      y: 410 + (dy * step) / 10,
    });
    await touch("touchStart", point(0));
    for (let step = 1; step <= 10; step++)
      await touch("touchMove", point(step));
    await touch(end);
  };
}

test("touch cancellation and partial release reset before the next touch swipe", async (t) => {
  const { page, ready, actions } = await discover(t, undefined, true);
  const swipe = await touchDrag(page);
  await swipe(150, 0, "touchCancel");
  await swipe(-55, 0);
  await swipe(-160, 0);
  await ready(2);
  await page.getByLabel("Reconsider passed profiles").click({ trial: true });
  assert.deepEqual(actions, [{ target_id: "1", action: "pass" }]);
});

test("vertical and diagonal touch gestures only browse, even after cancellation", async (t) => {
  const { page, ready, actions } = await discover(t, undefined, true);
  const swipe = await touchDrag(page);
  await swipe(0, 180); // No previous profile.
  await swipe(0, -35);
  await swipe(0, -230, "touchCancel");
  await ready(1);
  await swipe(0, -230);
  await ready(2);
  await swipe(154, -180);
  await ready(3);
  await swipe(0, 210);
  await ready(2);
  assert.deepEqual(actions, []);
  await swipe(165, 0);
  await ready(3);
  await page.getByLabel("Reconsider passed profiles").click({ trial: true });
  assert.deepEqual(actions, [{ target_id: "2", action: "like" }]);
});

test("web navigation exposes active tabs and labeled profile controls", async (t) => {
  const { page } = await discover(t);
  await page.route("**/api/v1/interests", (route) =>
    route.fulfill({ json: { items: [] } }),
  );
  const tab = (name) => page.getByRole("tab", { name, exact: true });
  await tab("Likes").click();
  await tab("Received").click();
  assert.equal(await tab("Likes").getAttribute("aria-selected"), "true");
  assert.equal(await tab("Received").getAttribute("aria-selected"), "true");
  assert.equal(await tab("Sent").getAttribute("aria-selected"), "false");
  await tab("Profile").click();
  for (const name of ["Add photo", "Settings", "Edit profile", "Edit photos"]) {
    await page.getByRole("button", { name, exact: true }).waitFor();
  }
});

test("phone Discover fills the space between navigation bars and keeps the portrait visible in landscape", async (t) => {
  const { page, actions, ready } = await discover(t, undefined, true);
  const photo = page.getByLabel("Person 1, photo 1");
  const portrait = await photo.boundingBox();
  const viewport = page.viewportSize();
  assert.equal(portrait.width, viewport.width);
  assert.ok(portrait.height >= viewport.height * 0.8);
  const like = await page.getByLabel("Like Person 1").boundingBox();
  assert.ok(like.x > portrait.width * 0.8);
  await page.setViewportSize({ width: 844, height: 390 });
  await ready(1);
  await page.waitForFunction(() => {
    const rect = document
      .querySelector('[aria-label="Person 1, photo 1"]')
      ?.getBoundingClientRect();
    return rect && rect.width <= rect.height && rect.height < 390;
  });
  const landscape = await photo.boundingBox();
  assert.ok(landscape.width <= landscape.height && landscape.height > 200);
  for (const label of [
    "Like Person 1",
    "Pass on Person 1",
    "View full profile",
    "Reconsider passed profiles",
    "Report or block",
  ]) {
    const box = await page.getByLabel(label).boundingBox();
    assert.ok(box.width >= 44 && box.height >= 44 && box.x > 690);
    assert.ok(
      box.y >= landscape.y &&
        box.y + box.height <= landscape.y + landscape.height,
    );
  }
  assert.deepEqual(actions, []);
});

test("wheel paging, profile details and Back keep the selected profile and right-side actions", async (t) => {
  const { page, ready, actions } = await discover(t);
  await page.mouse.move(500, 360);
  await page.mouse.wheel(0, 120);
  await ready(2);
  await page.mouse.wheel(0, -120);
  await ready(1);
  await page.mouse.wheel(0, 120);
  await ready(2);
  const photo = await page.getByLabel("Person 2, photo 1").boundingBox();
  const nav = await page
    .getByRole("tab", { name: "Discover", exact: true })
    .boundingBox();
  const detail = await page
    .getByRole("button", { name: "Open profile", exact: true })
    .boundingBox();
  const screen = page.viewportSize();
  assert.ok(photo.x >= nav.x + nav.width && photo.x - nav.x - nav.width < 40);
  assert.ok(photo.width >= screen.width * 0.45);
  assert.ok(
    detail.x >= photo.x + photo.width && detail.x - photo.x - photo.width < 40,
  );
  assert.equal(photo.y + photo.height, screen.height);
  assert.ok(photo.y < 100);
  for (const label of [
    "Like Person 2",
    "Pass on Person 2",
    "View full profile",
    "Reconsider passed profiles",
    "Report or block",
  ]) {
    const button = await page.getByLabel(label).boundingBox();
    assert.ok(button.x > photo.x + photo.width * 0.8);
    assert.ok(button.y + button.height < photo.y + photo.height / 2);
  }
  await page.getByLabel("View full profile").click();
  await page.waitForURL(origin + "/dating-profile/2");
  await page.getByText("Ask me about music").waitFor();
  await page.goBack();
  await ready(2);
  await page.getByLabel("Report or block").click();
  await page.waitForURL(origin + "/report?user_id=2");
  await page.goBack();
  await ready(2);
  assert.deepEqual(actions, []);
  await page.getByLabel("Pass on Person 2").click();
  await ready(3);
  await page.mouse.move(500, 360);
  await page.mouse.wheel(0, -120);
  await ready(1);
  await page.getByLabel("Reconsider passed profiles").click();
  await ready(2);
  await page.getByText("Passed profiles are eligible again.").waitFor();
  assert.deepEqual(actions, [{ target_id: "2", action: "pass" }]);
});

test("reconsider shows feedback when nothing changes and retries a failed reset", async (t) => {
  const { page, ready, actions } = await discover(t);
  const button = page.getByLabel("Reconsider passed profiles");
  await button.click();
  await page.getByText("No additional profiles available right now.").waitFor();
  await ready(1);
  assert.deepEqual(actions, []);
  await page.getByLabel("Pass on Person 1").click();
  await ready(2);
  await page.route(
    "**/api/v1/me/passes",
    (route) =>
      route.fulfill({
        status: 503,
        json: { error: { message: "Reset failed" } },
      }),
    { times: 1 },
  );
  await button.click();
  await page.getByText("Reset failed").waitFor();
  await ready(2);
  await page.getByRole("button", { name: "Try again" }).click();
  await ready(1);
  await page.getByText("Passed profiles are eligible again.").waitFor();
});

test("clicking reconsider during a pending pass waits for the save and restores the card", async (t) => {
  const pending = Promise.withResolvers();
  const { page, ready } = await discover(t, () => pending.promise);
  await page.getByLabel("Pass on Person 1").click();
  await ready(2);
  await page.getByLabel("Reconsider passed profiles").click();
  await page.getByText("Saving your swipes…").waitFor();
  pending.resolve(200);
  await ready(1);
  await page.getByText("Passed profiles are eligible again.").waitFor();
});

test("reconsider on the empty deck restores passes and preserves likes", async (t) => {
  const { page, ready, actions } = await discover(t);
  for (let id = 1; id <= 5; id++) {
    await ready(id);
    await page
      .getByLabel((id === 3 ? "Pass on" : "Like") + " Person " + id)
      .click();
  }
  await page.getByText("You’re all caught up").waitFor();
  await page
    .getByRole("button", { name: "Reconsider passed profiles" })
    .click();
  await ready(3);
  await page.getByLabel("Like Person 3").click();
  await page.getByText("You’re all caught up").waitFor();
  assert.equal(actions.length, 6);
});

test("reconsidering the fourth of five cards leaves all five reachable by swiping up", async (t) => {
  const { page, ready, actions } = await discover(t);
  await page.mouse.move(500, 360);
  for (const id of [2, 3, 4]) {
    await page.mouse.wheel(0, 120);
    await ready(id);
  }
  await page.getByLabel("Pass on Person 4").click();
  await ready(5);
  await page.getByLabel("Reconsider passed profiles").click();
  await ready(4);
  await page.getByText("1 of 5").waitFor();
  await page.mouse.move(500, 360);
  for (const id of [1, 2, 3, 5]) {
    await page.mouse.wheel(0, 120);
    await ready(id);
  }
  await page.getByText("5 of 5").waitFor();
  assert.deepEqual(actions, [{ target_id: "4", action: "pass" }]);
});

test("a reset with two cards and a cursor loads the next page without a decision", async (t) => {
  const { page, ready, actions } = await discover(t);
  const cursors = [];
  await page.route("**/api/v1/discovery*", async (route) => {
    const cursor = new URL(route.request().url()).searchParams.get("cursor");
    cursors.push(cursor);
    return route.fulfill({
      json: cursor
        ? { items: people.slice(2), next_cursor: null }
        : { items: people.slice(0, 2), next_cursor: "next/+&" },
    });
  });
  await page.getByLabel("Reconsider passed profiles").click();
  await page.getByText("1 of 2+").waitFor();
  await page.mouse.move(500, 360);
  await page.mouse.wheel(0, 120);
  await ready(2);
  await page.getByText("2 of 5").waitFor();
  await page.mouse.wheel(0, 120);
  await ready(3);
  assert.deepEqual(cursors, [null, "next/+&"]);
  assert.deepEqual(actions, []);
});

test("mouse drags browse in both directions and never trigger a nested action", async (t) => {
  const { page, ready, actions } = await discover(t);
  const like = await page.getByLabel("Like Person 1").boundingBox();
  await page.mouse.move(like.x + 25, like.y + 25);
  await page.mouse.down();
  await page.mouse.move(like.x + 25, like.y - 95, { steps: 10 });
  await page.mouse.up();
  await ready(2);
  await page.mouse.move(500, 320);
  await page.mouse.down();
  await page.mouse.move(500, 510, { steps: 10 });
  await page.mouse.up();
  await ready(1);
  assert.deepEqual(actions, []);
});

test("profile info interrupts snap-back safely and browser Back restores Discover", async (t) => {
  const { page, actions, ready, drag } = await discover(t);
  const details = page.getByLabel("View Person 1's profile");
  const box = await details.boundingBox();
  await drag(-55, box.y + box.height / 2);
  await page.getByLabel("View full profile").click();
  await page.waitForURL(origin + "/dating-profile/1");
  await page.getByText("Ask me about music").waitFor();
  await page.goBack();
  await page.waitForURL(origin + "/discover");
  await ready(1);
  assert.deepEqual(actions, []);
  await drag(180);
  await ready(2);
});

test("browser Back visits the previous tabs in order", async (t) => {
  const { page, ready } = await discover(t);
  await page.getByText("Chats", { exact: true }).click();
  await page.waitForURL(origin + "/chats");
  await page.getByText("Explore", { exact: true }).click();
  await page.waitForURL(origin + "/communities");
  await page.goBack();
  await page.waitForURL(origin + "/chats");
  await page.getByLabel("Search likes and conversations").waitFor();
  await page.goBack();
  await page.waitForURL(origin + "/discover");
  await ready(1);
});

test("pending and failed saves do not lock the deck, retry saves the same decision", async (t) => {
  const first = Promise.withResolvers();
  const { page, actions, drag, ready } = await discover(t, (n) =>
    n === 1 ? first.promise : 200,
  );
  await drag(-180);
  await ready(2);
  await drag(180);
  await ready(3);
  first.resolve(503);
  const retry = page.getByRole("button", { name: "Try again" });
  await retry.waitFor();
  await ready(3);
  await drag(-190);
  await ready(4);
  await retry.click();
  await page.getByLabel("Reconsider passed profiles").click({ trial: true });
  assert.deepEqual(actions, [
    { target_id: "1", action: "pass" },
    { target_id: "2", action: "like" },
    { target_id: "3", action: "pass" },
    { target_id: "1", action: "pass" },
  ]);
});
