import assert from "node:assert/strict";
import test from "node:test";
import {
  datingValidationError,
  isDatingProfileComplete,
} from "../src/features/dating/readiness.ts";

const complete = {
  bio: "Coffee, coding and weekend walks.",
  prompt: "",
  gender: "man",
  interested_in: ["woman"],
  min_age: 18,
  max_age: 30,
  intention: "figuring_it_out",
  discoverable: true,
  show_communities: false,
};

test("basic onboarding alone does not unlock discovery", () => {
  assert.equal(isDatingProfileComplete(null, 1), false);
  assert.equal(isDatingProfileComplete(complete, 0), false);
  assert.equal(isDatingProfileComplete({ ...complete, bio: "" }, 1), false);
  assert.equal(isDatingProfileComplete(complete, 1), true);
});

test("completed paused accounts bypass setup without being re-enabled", () => {
  const paused = { ...complete, discoverable: false };
  assert.equal(isDatingProfileComplete(paused, 1), true);
  assert.equal(paused.discoverable, false);
  assert.equal(isDatingProfileComplete({ ...paused, bio: "" }, 1), false);
});

test("bio counts Unicode characters and excludes surrounding whitespace", () => {
  assert.notEqual(datingValidationError({ ...complete, bio: "   hi   " }), "");
  assert.notEqual(datingValidationError({ ...complete, bio: "😀".repeat(5) }), "");
  assert.equal(datingValidationError({ ...complete, bio: "😀".repeat(10) }), "");
  assert.notEqual(datingValidationError({ ...complete, bio: "a".repeat(501) }), "");
});

test("gender, reciprocal preferences and intention must be valid", () => {
  for (const update of [
    { gender: "" },
    { interested_in: [] },
    { interested_in: ["invalid"] },
    { interested_in: ["woman", "woman"] },
    { intention: "" },
  ]) {
    assert.equal(isDatingProfileComplete({ ...complete, ...update }, 1), false);
  }
});

test("age range is adult, ordered and made of whole numbers", () => {
  for (const [min_age, max_age] of [[17, 30], [18, 121], [40, 30], [18.5, 30], [18, NaN]]) {
    assert.notEqual(datingValidationError({ ...complete, min_age, max_age }), "");
  }
  assert.equal(datingValidationError({ ...complete, min_age: 18, max_age: 120 }), "");
});

test("settings can save a paused draft but cannot enable a short bio", () => {
  assert.equal(datingValidationError({ ...complete, bio: "", discoverable: false }), "");
  assert.notEqual(datingValidationError({ ...complete, bio: "", discoverable: true }), "");
});
