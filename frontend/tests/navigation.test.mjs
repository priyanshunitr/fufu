import test from "node:test";
import assert from "node:assert/strict";
import {
  resolveDestination,
  tabNames,
  screenNames,
} from "../src/navigation/routes.ts";

test("existing tab paths and grouped aliases select the same nested tab", () => {
  for (const tab of tabNames) {
    const expected = { name: "tabs", params: { screen: tab, params: {} } };
    assert.deepEqual(resolveDestination("/" + tab), expected);
    assert.deepEqual(resolveDestination("/(tabs)/" + tab), expected);
  }
});
test("all standalone screens remain routable", () => {
  for (const screen of screenNames)
    assert.equal(resolveDestination("/" + screen).name, screen);
  assert.equal(resolveDestination("/").name, "index");
});
test("detail IDs and report context survive navigation", () => {
  for (const route of ["chat", "community", "dating-profile", "post"]) {
    assert.deepEqual(resolveDestination(`/${route}/abc%20123`), {
      name: route,
      params: { id: "abc 123" },
    });
  }
  assert.deepEqual(
    resolveDestination({
      pathname: "/report?user_id=old",
      params: { user_id: "user-1", post_id: "post-2" },
    }),
    {
      name: "report",
      params: { user_id: "user-1", post_id: "post-2" },
    },
  );
  assert.deepEqual(
    resolveDestination({ pathname: "/chat/[id]", params: { id: "match-1" } }),
    { name: "chat", params: { id: "match-1" } },
  );
});
test("unknown routes fail visibly instead of opening an unrelated screen", () => {
  assert.throws(() => resolveDestination("/missing"), /Unknown route/);
  assert.throws(() => resolveDestination("/chat/id/extra"), /Unknown route/);
});
