import assert from "node:assert/strict";
import test from "node:test";
import { createDiscoveryQueue } from "../src/features/dating/discoveryQueue.ts";

const people = (start = 1, count = 20) =>
  Array.from({ length: count }, (_, i) => ({
    id: String(start + i),
    display_name: `Person ${start + i}`,
    age: 23,
    bio: "Preview profile",
    prompt: "",
    intention: "relationship",
    interests: [],
    shared_interests: [],
    shared_communities: [],
    photos: [`photo-${start + i}`],
  }));
const deferred = () => {
  let resolve, reject;
  const promise = new Promise((yes, no) => {
    resolve = yes;
    reject = no;
  });
  return { promise, resolve, reject };
};
const settle = () => new Promise((resolve) => setImmediate(resolve));
const pass = (queue) => queue.decide(queue.getSnapshot().items[0], "pass");
const ok = () => Promise.resolve({ match_id: null });

test("sync removes remote swipes, updates photos and refills an empty deck without flashing", async () => {
  let available = people(1, 3);
  const queue = createDiscoveryQueue({ fetch: async () => available, save: ok });
  await queue.refresh();
  const original = queue.getSnapshot();
  await queue.sync();
  assert.equal(queue.getSnapshot(), original);
  available = [{ ...available[1], photos: ["updated"] }, available[2]];
  const request = queue.sync();
  assert.equal(queue.getSnapshot(), original);
  await request;
  assert.deepEqual(queue.getSnapshot().items, available);
  assert.equal(queue.getSnapshot().revision, original.revision);
  available = [];
  await queue.sync();
  assert.deepEqual(queue.getSnapshot().items, []);
  available = people(7, 1);
  await queue.sync();
  assert.deepEqual(queue.getSnapshot().items, available);
});

test("a delayed sync cannot undo a local swipe, but a later reset of passes can", async () => {
  const pending = deferred();
  let reads = 0;
  const queue = createDiscoveryQueue({
    fetch: async () => ++reads === 2 ? pending.promise : people(1, 3),
    save: ok,
  });
  await queue.refresh();
  const sync = queue.sync();
  pass(queue);
  await settle();
  pending.resolve(people(1, 3));
  await sync;
  assert.equal(queue.getSnapshot().items[0].id, "2");
  await queue.sync();
  assert.equal(queue.getSnapshot().items[0].id, "1");
});

test("sync skips paused decks and failed decisions and keeps ready cards on network loss", async () => {
  let reads = 0;
  const queue = createDiscoveryQueue({
    fetch: async () => {
      if (++reads > 1) throw new Error("Offline");
      return people(1, 3);
    },
    save: async () => { throw new Error("Offline"); },
  });
  await queue.refresh();
  const ready = queue.getSnapshot();
  await queue.sync();
  assert.equal(queue.getSnapshot(), ready);
  pass(queue);
  await settle();
  await queue.sync();
  assert.equal(queue.getSnapshot().failed, 1);
  queue.pause();
  await queue.sync();
  assert.equal(reads, 2);
});

test("rapid swipes advance immediately while saves are still pending", async () => {
  let reads = 0;
  const saves = [];
  const queue = createDiscoveryQueue({
    fetch: async () => {
      reads++;
      return people();
    },
    save: () => {
      const job = deferred();
      saves.push(job);
      return job.promise;
    },
  });
  await queue.refresh();
  pass(queue);
  pass(queue);
  pass(queue);
  assert.equal(queue.getSnapshot().items[0].id, "4");
  assert.equal(queue.getSnapshot().pending, 3);
  assert.equal(queue.getSnapshot().loading, false);
  assert.equal(reads, 1);
  saves.forEach((job) => job.resolve({ match_id: null }));
  await settle();
  assert.equal(queue.getSnapshot().pending, 0);
  assert.equal(reads, 1);
});

test("deduplicates overlapping refills after a burst of swipes", async () => {
  let reads = 0;
  const queue = createDiscoveryQueue({
    fetch: async () =>
      ++reads === 1 ? people() : [...people(11), people(11)[0]],
    save: ok,
  });
  await queue.refresh();
  for (let i = 0; i < 10; i++) pass(queue);
  await settle();
  assert.equal(reads, 2);
  assert.deepEqual(
    queue.getSnapshot().items.map((p) => p.id),
    people(11).map((p) => p.id),
  );
  assert.equal(queue.getSnapshot().loading, false);
});

test("an in-flight refill cannot bring back someone swiped during the request", async () => {
  let reads = 0;
  const refill = deferred();
  const queue = createDiscoveryQueue({
    fetch: () => (++reads === 1 ? Promise.resolve(people()) : refill.promise),
    save: ok,
  });
  await queue.refresh();
  for (let i = 0; i < 10; i++) pass(queue);
  await settle();
  pass(queue);
  await settle();
  refill.resolve(people(11));
  await settle();
  assert.equal(queue.getSnapshot().items[0].id, "12");
  assert.equal(
    queue.getSnapshot().items.some((p) => p.id === "11"),
    false,
  );
  assert.equal(new Set(queue.getSnapshot().items.map((p) => p.id)).size, 19);
});

test("a small pool is consumed without refetching after every swipe", async () => {
  let reads = 0;
  const queue = createDiscoveryQueue({
    fetch: async () => {
      reads++;
      return people(1, 7);
    },
    save: ok,
  });
  await queue.refresh();
  for (let i = 0; i < 7; i++) {
    pass(queue);
    await settle();
  }
  assert.equal(reads, 1);
  assert.equal(queue.getSnapshot().items.length, 0);
  assert.equal(queue.getSnapshot().pending, 0);
});

test("failed saves pause new swipes and retry the same id and action", async () => {
  const calls = [];
  const queue = createDiscoveryQueue({
    fetch: async () => people(),
    save: async (id, action) => {
      calls.push([id, action]);
      if (calls.length === 1)
        throw new Error("Timed out after a possible commit");
      return { match_id: "match-1" };
    },
  });
  await queue.refresh();
  queue.decide(queue.getSnapshot().items[0], "like");
  await settle();
  assert.equal(queue.getSnapshot().failed, 1);
  assert.equal(pass(queue), false);
  assert.equal(queue.getSnapshot().items[0].id, "2");
  await queue.retry();
  assert.deepEqual(calls, [
    ["1", "like"],
    ["1", "like"],
  ]);
  assert.equal(queue.getSnapshot().failed, 0);
  assert.equal(queue.getSnapshot().matches[0].id, "match-1");
});

test("returning to Discover ignores obsolete responses and revalidates the deck", async () => {
  const old = deferred();
  let reads = 0,
    oldSignal;
  const queue = createDiscoveryQueue({
    fetch: (signal) => {
      if (++reads === 1) {
        oldSignal = signal;
        return old.promise;
      }
      return Promise.resolve(people(50));
    },
    save: ok,
  });
  const first = queue.refresh();
  queue.pause();
  await queue.refresh();
  assert.equal(oldSignal.aborted, true);
  old.resolve(people());
  await first;
  assert.equal(queue.getSnapshot().items[0].id, "50");
});

test("refill failure leaves ready cards visible and retry tops up the queue", async () => {
  let reads = 0;
  const queue = createDiscoveryQueue({
    fetch: async () => {
      reads++;
      if (reads === 2) throw new Error("Offline");
      return reads === 1 ? people() : people(11);
    },
    save: ok,
  });
  await queue.refresh();
  for (let i = 0; i < 10; i++) pass(queue);
  await settle();
  assert.equal(queue.getSnapshot().items.length, 10);
  assert.equal(queue.getSnapshot().loading, false);
  assert.equal(queue.getSnapshot().error, "Offline");
  await queue.retry();
  assert.equal(queue.getSnapshot().items.length, 20);
  assert.equal(queue.getSnapshot().error, "");
});

test("out-of-order match responses are queued without overwriting each other", async () => {
  const jobs = [deferred(), deferred()];
  let saves = 0;
  const queue = createDiscoveryQueue({
    fetch: async () => people(),
    save: () => jobs[saves++].promise,
  });
  await queue.refresh();
  queue.decide(queue.getSnapshot().items[0], "like");
  queue.decide(queue.getSnapshot().items[0], "like");
  jobs[1].resolve({ match_id: "second" });
  jobs[0].resolve({ match_id: "first" });
  await settle();
  assert.deepEqual(
    queue.getSnapshot().matches.map((m) => m.id),
    ["second", "first"],
  );
  queue.dismissMatch();
  assert.equal(queue.getSnapshot().matches[0].id, "first");
});

test("unavailable profiles do not trap the queue in an endless retry", async () => {
  const queue = createDiscoveryQueue({
    fetch: async () => people(1, 2),
    save: async () => {
      throw Object.assign(new Error("Gone"), { status: 404 });
    },
  });
  await queue.refresh();
  pass(queue);
  await settle();
  assert.equal(queue.getSnapshot().failed, 0);
  assert.equal(queue.getSnapshot().items[0].id, "2");
  assert.match(queue.getSnapshot().error, /no longer available/);
});

test("starts replenishing before the ten-profile lookahead runs low", async () => {
  let reads = 0;
  const refill = deferred();
  const queue = createDiscoveryQueue({
    fetch: () => (++reads === 1 ? Promise.resolve(people()) : refill.promise),
    save: ok,
  });
  await queue.refresh();
  for (let i = 0; i < 5; i++) pass(queue);
  await settle();
  assert.equal(reads, 2);
  assert.equal(queue.getSnapshot().items.length, 15);
  assert.equal(queue.getSnapshot().loading, false);
  refill.resolve(people(6));
  await settle();
  assert.equal(queue.getSnapshot().items.length, 20);
});
