import type { DatingProfile } from "./types";
import type { Page } from "../../lib/api";

export const DISCOVERY_LOOKAHEAD = 10;
// Refill early so another five swipes can happen while the next batch is in flight.
const REFILL_AT = DISCOVERY_LOOKAHEAD + 5;
type Action = "like" | "pass";
type Match = { id: string; name: string };
type Decision = {
  person: DatingProfile;
  action: Action;
  failed: boolean;
  saving?: Promise<void>;
};
export type DiscoveryState = {
  items: DatingProfile[];
  index: number;
  hasMore: boolean;
  loading: boolean;
  error: string;
  pending: number;
  reconsidering: boolean;
  failed: number;
  matches: Match[];
  revision: number;
};

// Kept outside React so delayed requests and rapid swipes can be tested directly.
export function createDiscoveryQueue(deps: {
  fetch: (
    signal: AbortSignal,
    cursor: string | null,
  ) => Promise<Page<DatingProfile>>;
  resetPasses: (signal: AbortSignal) => Promise<void>;
  save: (id: string, action: Action) => Promise<{ match_id: string | null }>;
}) {
  let state: DiscoveryState = {
    items: [],
    index: 0,
    hasMore: false,
    loading: true,
    error: "",
    pending: 0,
    reconsidering: false,
    failed: 0,
    matches: [],
    revision: 0,
  };
  const listeners = new Set<() => void>();
  const excluded = new Set<string>();
  const decisions = new Map<string, Decision>();
  let request: AbortController | null = null;
  let generation = 0;
  let actionRevision = 0;
  let active = false;
  // Remember only the position by ID while the deck is cleared off-screen.
  let resumeId: string | undefined;
  let lastPassId: string | undefined;
  let frontId: string | undefined;
  let nextCursor: string | null = null;
  let pageDepth = 1;
  let visited = new Set<string>();
  let exhausted = false;
  const publish = (update: Partial<DiscoveryState>) => {
    state = { ...state, ...update };
    listeners.forEach((listener) => listener());
  };
  const counts = () => {
    const failed = [...decisions.values()].filter((d) => d.failed).length;
    publish({ failed, pending: decisions.size - failed });
  };
  async function fetchBatch(
    mode: "more" | "sync" | "reconsider" | "refresh" = "more",
  ) {
    const sync = mode === "sync";
    const reconsider = mode === "reconsider";
    if (!active || request || (mode === "more" && exhausted)) return;
    if (state.reconsidering && !reconsider) return;
    if (sync && (decisions.size || state.error)) return;
    // The server may have reset passes on another device since our last save.
    if (sync || reconsider) excluded.clear();
    const controller = new AbortController();
    request = controller;
    const started = generation;
    const startedActions = actionRevision;
    if (!sync) publish({ loading: state.items.length === 0, error: "" });
    try {
      // Revalidate the pages already browsed, so a foreground sync or return
      // from profile details cannot silently drop everything past page one.
      const append = mode === "more";
      let cursor = append ? nextCursor : null;
      const seen = append ? new Set(visited) : new Set<string>();
      const incoming: DatingProfile[] = [];
      let pages = 0;
      do {
        if (cursor) seen.add(cursor);
        const page = await deps.fetch(controller.signal, cursor);
        if (started !== generation || controller.signal.aborted) return;
        incoming.push(...page.items);
        pages++;
        cursor = page.next_cursor || null;
        if (cursor && seen.has(cursor)) cursor = null;
      } while (cursor && !append && pages < pageDepth);
      pageDepth = append && nextCursor ? pageDepth + pages : pages;
      nextCursor = cursor;
      visited = seen;
      // Older servers return 20 rows without a cursor. Re-query those only
      // after decisions change eligibility, never on ordinary scrolling.
      exhausted = !cursor && (pageDepth > 1 || incoming.length < 20);
      // A full refresh reflects swipes, blocks and changed preferences on
      // other devices. Still exclude any decisions made during this request.
      const existing = mode === "more" ? state.items : [];
      const ids = new Set(existing.map((p) => p.id));
      const fresh = incoming.filter((person) => {
        if (excluded.has(person.id) || ids.has(person.id)) return false;
        ids.add(person.id);
        return true;
      });
      const items = [...existing, ...fresh];
      // The reset returns 204. Only show profiles that the API still considers eligible.
      let restored: DatingProfile | undefined;
      if (reconsider) {
        const before = new Set(state.items.map((p) => p.id));
        restored =
          items.find((p) => p.id === lastPassId && !before.has(p.id)) ??
          items.find((p) => !before.has(p.id));
        lastPassId = undefined;
        frontId = restored?.id ?? state.items[state.index]?.id;
      }
      // Keep the restored card first instead of starting halfway down the list.
      // Leave the server's cursor untouched when changing presentation order.
      const front = items.findIndex((p) => p.id === frontId);
      if (front > 0) items.unshift(...items.splice(front, 1));
      if (front < 0) frontId = undefined;
      if (
        sync &&
        state.hasMore === !!cursor &&
        JSON.stringify(items) === JSON.stringify(state.items)
      )
        return;
      const visibleId =
        restored?.id ?? state.items[state.index]?.id ?? resumeId;
      const retained = items.findIndex((p) => p.id === visibleId);
      resumeId = undefined;
      publish({
        items,
        hasMore: !!cursor,
        index: reconsider
          ? 0
          : retained >= 0
            ? retained
            : Math.max(0, Math.min(state.index, items.length - 1)),
        loading: false,
        revision: state.revision + (reconsider ? 1 : 0),
      });
      return !!restored;
    } catch (error) {
      if (!sync && started === generation && !controller.signal.aborted)
        publish({
          loading: false,
          error:
            error instanceof Error
              ? error.message
              : "Could not load more profiles.",
        });
    } finally {
      if (request === controller) {
        request = null;
        // A swipe may have committed while this request still contained old results.
        if (
          !state.error &&
          !state.reconsidering &&
          ((startedActions !== actionRevision &&
            state.items.length - state.index <= REFILL_AT) ||
            (nextCursor && state.index >= state.items.length - 1))
        )
          void fetchBatch();
      }
    }
  }
  function send(decision: Decision) {
    decision.saving = save(decision);
    return decision.saving;
  }
  async function save(decision: Decision) {
    decision.failed = false;
    counts();
    try {
      const result = await deps.save(decision.person.id, decision.action);
      decisions.delete(decision.person.id);
      actionRevision++;
      if (
        result.match_id &&
        !state.matches.some((match) => match.id === result.match_id)
      )
        publish({
          matches: [
            ...state.matches,
            { id: result.match_id, name: decision.person.display_name },
          ],
        });
    } catch (error) {
      const status =
        error && typeof error === "object" && "status" in error
          ? error.status
          : undefined;
      if (
        status === 400 ||
        status === 403 ||
        status === 404 ||
        status === 409
      ) {
        decisions.delete(decision.person.id);
        publish({
          error: "That profile is no longer available for this swipe.",
        });
      } else {
        // Retry the exact same decision: a timeout may have happened after the server committed it.
        decision.failed = true;
      }
    } finally {
      counts();
      if (state.items.length - state.index <= REFILL_AT) void fetchBatch();
    }
  }
  return {
    subscribe(listener: () => void) {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    getSnapshot: () => state,
    sync: () => fetchBatch("sync"),
    async reconsider() {
      if (!active || state.reconsidering || state.failed) return;
      const started = generation;
      request?.abort();
      const controller = new AbortController();
      request = controller;
      publish({ reconsidering: true, error: "" });
      try {
        // A delayed pass must finish before the delete or it can hide the profile again.
        await Promise.all([...decisions.values()].map((d) => d.saving));
        if (started !== generation || state.failed) return;
        await deps.resetPasses(controller.signal);
        if (started !== generation) return;
        request = null;
        return await fetchBatch("reconsider");
      } catch (error) {
        if (started === generation) throw error;
      } finally {
        if (request === controller) request = null;
        if (started === generation) {
          publish({ reconsidering: false });
          if (nextCursor && !state.error && state.items.length <= 1)
            void fetchBatch();
        }
      }
    },
    refresh() {
      active = true;
      exhausted = false;
      nextCursor = null;
      visited.clear();
      if (!resumeId) pageDepth = 1;
      generation++;
      request?.abort();
      request = null;
      excluded.clear();
      decisions.forEach((_, id) => excluded.add(id));
      publish({
        items: [],
        index: 0,
        loading: true,
        reconsidering: false,
        error: "",
        revision: state.revision + 1,
      });
      return fetchBatch("refresh");
    },
    retry() {
      const failed = [...decisions.values()].filter((d) => d.failed);
      if (failed.length) return Promise.all(failed.map(send)).then(() => {});
      publish({ error: "" });
      return fetchBatch();
    },
    pause() {
      resumeId = state.items[state.index]?.id;
      active = false;
      generation++;
      request?.abort();
      request = null;
      publish({
        items: [],
        index: 0,
        loading: true,
        reconsidering: false,
        revision: state.revision + 1,
      });
    },
    browse(person: DatingProfile, direction: -1 | 1) {
      const index = state.index + direction;
      if (
        !active ||
        state.reconsidering ||
        state.items[state.index]?.id !== person.id ||
        !state.items[index]
      )
        return false;
      publish({ index });
      if (
        direction === 1 &&
        nextCursor &&
        !state.error &&
        state.items.length - index <= DISCOVERY_LOOKAHEAD + 1
      )
        void fetchBatch();
      return true;
    },
    decide(person: DatingProfile, action: Action) {
      if (
        !active ||
        state.reconsidering ||
        state.items[state.index]?.id !== person.id ||
        decisions.has(person.id)
      )
        return false;
      excluded.add(person.id);
      if (frontId === person.id) frontId = undefined;
      if (action === "pass") lastPassId = person.id;
      const decision = { person, action, failed: false };
      decisions.set(person.id, decision);
      const items = state.items.filter((item) => item.id !== person.id);
      publish({
        items,
        index: Math.max(0, Math.min(state.index, items.length - 1)),
      });
      void send(decision);
      return true;
    },
    dismissMatch() {
      publish({ matches: state.matches.slice(1) });
    },
  };
}
