import assert from "node:assert/strict";
import test from "node:test";
import { createDiscoveryQueue as createPagedQueue } from "../src/features/dating/discoveryQueue.ts";

// Older API responses return a single batch with no continuation cursor.
function createDiscoveryQueue(deps) {
  return createPagedQueue({
    ...deps,
    fetch: async (signal) => ({
      items: await deps.fetch(signal),
      next_cursor: null,
    }),
  });
}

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

test("browsing is reversible, bounded and only an explicit decision removes the selected profile", async () => {
  const calls = [];
  const profiles = people(1, 3);
  const queue = createDiscoveryQueue({
    fetch: async () => profiles,
    save: (id, action) => {
      calls.push([id, action]);
      return ok();
    },
  });
  await queue.refresh();
  const [first, second, third] = profiles;
  assert.equal(queue.browse(first, -1), false);
  assert.equal(queue.browse(first, 1), true);
  assert.equal(queue.decide(first, "like"), false);
  assert.equal(queue.browse(first, 1), false);
  assert.equal(queue.browse(second, 1), true);
  assert.equal(queue.browse(third, 1), false);
  assert.equal(queue.browse(third, -1), true);
  assert.deepEqual(queue.getSnapshot().items, profiles);
  assert.deepEqual(calls, []);
  assert.equal(queue.decide(second, "pass"), true);
  assert.deepEqual(queue.getSnapshot().items, [first, third]);
  assert.equal(queue.getSnapshot().index, 1);
  assert.equal(queue.decide(third, "like"), true);
  assert.equal(queue.getSnapshot().index, 0);
  assert.deepEqual(queue.getSnapshot().items, [first]);
  assert.deepEqual(calls, [
    ["2", "pass"],
    ["3", "like"],
  ]);
});

test("refresh and sync retain a browsed profile by ID only while still available", async () => {
  let available = people(1, 4);
  const queue = createDiscoveryQueue({
    fetch: async () => available,
    save: ok,
  });
  await queue.refresh();
  queue.browse(available[0], 1);
  queue.browse(available[1], 1);
  available = people(2, 3);
  await queue.sync();
  assert.equal(queue.getSnapshot().index, 1);
  queue.pause();
  assert.equal(queue.getSnapshot().items.length, 0);
  available = people(1, 4);
  await queue.refresh();
  assert.equal(queue.getSnapshot().index, 2);
  available = people(4, 1);
  await queue.sync();
  assert.equal(queue.getSnapshot().index, 0);
  assert.equal(queue.getSnapshot().items[0].id, "4");
});

test("reconsider only selects profiles returned by the fresh eligibility check", async () => {
  const [first, second, third] = people(1, 3);
  let available = [first, second, third];
  const queue = createDiscoveryQueue({
    fetch: async () => available,
    save: ok,
    resetPasses: async () => {
      // The latest pass (third) is no longer eligible.
      available = [first, second];
    },
  });
  await queue.refresh();
  queue.browse(first, 1);
  queue.decide(second, "pass");
  queue.decide(third, "pass");
  assert.equal(await queue.reconsider(), true);
  assert.deepEqual(queue.getSnapshot().items, [second, first]);
  assert.equal(queue.getSnapshot().index, 0);
  assert.equal(await queue.reconsider(), false);
  assert.equal(queue.getSnapshot().index, 0);
});

test("reconsider puts the last pass first without hiding earlier cards on sync or return", async () => {
  const cards = people(1, 5);
  const queue = createDiscoveryQueue({
    fetch: async () => cards,
    save: ok,
    resetPasses: async () => {},
  });
  await queue.refresh();
  for (const card of cards.slice(0, 3)) queue.browse(card, 1);
  queue.decide(cards[3], "pass");
  await queue.reconsider();
  await queue.sync();
  assert.equal(queue.getSnapshot().index, 0);
  assert.deepEqual(
    queue.getSnapshot().items.map((p) => p.id),
    ["4", "1", "2", "3", "5"],
  );
  queue.browse(cards[3], 1);
  queue.pause();
  await queue.refresh();
  assert.equal(queue.getSnapshot().index, 1);
  assert.equal(queue.getSnapshot().items[1].id, "1");
});

test("browsing pages beyond 20, revalidating and returning from details retains the current profile", async () => {
  const cards = people(1, 42);
  const queue = createPagedQueue({
    fetch: async (_, cursor) => {
      const offset = Number(cursor);
      return {
        items: cards.slice(offset, offset + 20),
        next_cursor: offset + 20 < cards.length ? String(offset + 20) : null,
      };
    },
    resetPasses: async () => {},
    save: () => assert.fail("unexpected swipe"),
  });
  await queue.refresh();
  await queue.reconsider();
  assert.equal(queue.getSnapshot().hasMore, true);
  for (const p of cards.slice(0, -1)) {
    assert.equal(queue.browse(p, 1), true);
    await settle();
  }
  await queue.sync();
  assert.equal(queue.getSnapshot().index, 41);
  queue.pause();
  await queue.refresh();
  assert.equal(queue.getSnapshot().index, 41);
  assert.deepEqual(queue.getSnapshot().items, cards);
  assert.equal(queue.getSnapshot().hasMore, false);
});

test("a short page with a cursor continues, deduplicates overlaps and stops on a repeated cursor", async () => {
  const calls = [];
  const queue = createPagedQueue({
    fetch: async (_, cursor) => {
      calls.push(cursor);
      return {
        items: cursor ? people(2, 3) : people(1, 2),
        next_cursor: "more",
      };
    },
    save: ok,
  });
  await queue.refresh();
  queue.browse(queue.getSnapshot().items[0], 1);
  await settle();
  assert.deepEqual(queue.getSnapshot().items, people(1, 4));
  assert.equal(queue.getSnapshot().hasMore, false);
  assert.deepEqual(calls, [null, "more"]);
});

test("a failed pass or leaving Discover cancels a queued reset", async () => {
  for (const leave of [true, false]) {
    const pending = deferred();
    let resets = 0;
    const queue = createDiscoveryQueue({
      fetch: async () => people(1, 2),
      save: () => pending.promise,
      resetPasses: async () => {
        resets++;
      },
    });
    await queue.refresh();
    pass(queue);
    const result = queue.reconsider();
    assert.equal(queue.getSnapshot().reconsidering, true);
    if (leave) {
      queue.pause();
      pending.resolve({ match_id: null });
    } else {
      pending.reject(new Error("Offline"));
    }
    await result;
    assert.equal(resets, 0);
    assert.equal(queue.getSnapshot().reconsidering, false);
    assert.equal(queue.getSnapshot().failed, leave ? 0 : 1);
  }
});

test("sync removes remote swipes, updates photos and refills an empty deck without flashing", async () => {
  let available = people(1, 3);
  const queue = createDiscoveryQueue({
    fetch: async () => available,
    save: ok,
  });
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
    fetch: async () => (++reads === 2 ? pending.promise : people(1, 3)),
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
    save: async () => {
      throw new Error("Offline");
    },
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

test("failed saves allow other swipes and retry only the original id and action", async () => {
  const calls = [];
  const queue = createDiscoveryQueue({
    fetch: async () => people(),
    save: async (id, action) => {
      calls.push([id, action]);
      if (calls.length === 1)
        throw new Error("Timed out after a possible commit");
      return { match_id: action === "like" ? "match-1" : null };
    },
  });
  await queue.refresh();
  queue.decide(queue.getSnapshot().items[0], "like");
  await settle();
  assert.equal(queue.getSnapshot().failed, 1);
  assert.equal(pass(queue), true);
  await settle();
  assert.equal(queue.getSnapshot().items[0].id, "3");
  assert.equal(queue.getSnapshot().failed, 1);
  await queue.retry();
  assert.deepEqual(calls, [
    ["1", "like"],
    ["2", "pass"],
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
