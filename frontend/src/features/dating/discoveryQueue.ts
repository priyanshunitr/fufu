import type { DatingProfile } from "./types";

export const DISCOVERY_LOOKAHEAD = 10;
// Refill early so another five swipes can happen while the next batch is in flight.
const REFILL_AT = DISCOVERY_LOOKAHEAD + 5;
type Action = "like" | "pass";
type Match = { id: string; name: string };
type Decision = { person: DatingProfile; action: Action; failed: boolean };
export type DiscoveryState = {
  items: DatingProfile[];
  loading: boolean;
  error: string;
  pending: number;
  failed: number;
  matches: Match[];
  revision: number;
};

// Kept outside React so delayed requests and rapid swipes can be tested directly.
export function createDiscoveryQueue(deps: {
  fetch: (signal: AbortSignal) => Promise<DatingProfile[]>;
  save: (id: string, action: Action) => Promise<{ match_id: string | null }>;
}) {
  let state: DiscoveryState = {
    items: [],
    loading: true,
    error: "",
    pending: 0,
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
  let exhausted = false;
  const publish = (update: Partial<DiscoveryState>) => {
    state = { ...state, ...update };
    listeners.forEach((listener) => listener());
  };
  const counts = () => {
    const failed = [...decisions.values()].filter((d) => d.failed).length;
    publish({ failed, pending: decisions.size - failed });
  };
  async function fetchBatch(sync = false) {
    if (!active || request || (!sync && exhausted)) return;
    if (sync && (decisions.size || state.error)) return;
    // The server may have reset passes on another device since our last save.
    if (sync) excluded.clear();
    const controller = new AbortController();
    request = controller;
    const started = generation;
    const startedActions = actionRevision;
    if (!sync) publish({ loading: state.items.length === 0, error: "" });
    try {
      const incoming = await deps.fetch(controller.signal);
      if (started !== generation || controller.signal.aborted) return;
      exhausted = incoming.length < 20;
      // A full refresh reflects swipes, blocks and changed preferences on
      // other devices. Still exclude any decisions made during this request.
      const existing = sync ? [] : state.items;
      const ids = new Set(existing.map((p) => p.id));
      const fresh = incoming.filter((person) => {
        if (excluded.has(person.id) || ids.has(person.id)) return false;
        ids.add(person.id);
        return true;
      });
      const items = [...existing, ...fresh].slice(0, 20);
      if (sync && JSON.stringify(items) === JSON.stringify(state.items)) return;
      publish({
        items,
        loading: false,
      });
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
          startedActions !== actionRevision &&
          state.items.length <= REFILL_AT &&
          !state.error
        )
          void fetchBatch();
      }
    }
  }
  async function send(decision: Decision) {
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
      if (!state.failed && state.items.length <= REFILL_AT) void fetchBatch();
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
    sync: () => fetchBatch(true),
    refresh() {
      active = true;
      exhausted = false;
      generation++;
      request?.abort();
      request = null;
      excluded.clear();
      decisions.forEach((_, id) => excluded.add(id));
      publish({
        items: [],
        loading: true,
        error: "",
        revision: state.revision + 1,
      });
      return fetchBatch();
    },
    retry() {
      const failed = [...decisions.values()].filter((d) => d.failed);
      if (failed.length) return Promise.all(failed.map(send)).then(() => {});
      publish({ error: "" });
      return fetchBatch();
    },
    pause() {
      active = false;
      generation++;
      request?.abort();
      request = null;
      publish({ items: [], loading: true, revision: state.revision + 1 });
    },
    decide(person: DatingProfile, action: Action) {
      if (
        !active ||
        state.failed ||
        state.items[0]?.id !== person.id ||
        decisions.has(person.id)
      )
        return false;
      excluded.add(person.id);
      const decision = { person, action, failed: false };
      decisions.set(person.id, decision);
      publish({ items: state.items.slice(1) });
      void send(decision);
      return true;
    },
    dismissMatch() {
      publish({ matches: state.matches.slice(1) });
    },
  };
}
