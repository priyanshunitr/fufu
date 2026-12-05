import { useCallback, useState } from "react";
import { AppState } from "react-native";
import { useFocusEffect } from "../../navigation";
import { api, message, Page } from "../../lib/api";
import { Match } from "../dating/types";
export type Message = {
  id: string;
  sequence: string;
  client_id: string;
  body: string;
  mine: boolean;
  read: boolean;
  created_at: string;
};
type State = {
  id: string;
  match: Match | null;
  items: Message[];
  next: string | null;
  error: string;
};
export function useChat(id: string) {
  const [state, setState] = useState<State>({
    id: "",
    match: null,
    items: [],
    next: null,
    error: "",
  });
  const [revision, setRevision] = useState(0);
  const [busy, setBusy] = useState(false);
  const refresh = useCallback(async () => {
    setRevision((v) => v + 1);
  }, []);
  useFocusEffect(
    useCallback(() => {
      void revision;
      const controller = new AbortController();
      let fetching = false;
      async function poll() {
        if (fetching || AppState.currentState === "background") return;
        fetching = true;
        try {
          const [match, page] = await Promise.all([
            api<Match>("/matches/" + id, { signal: controller.signal }),
            api<Page<Message>>("/matches/" + id + "/messages", {
              signal: controller.signal,
            }),
          ]);
          if (controller.signal.aborted) return;
          setState((prev) => {
            const overlap =
              prev.id === id &&
              page.items.some((m) => prev.items.some((p) => p.id === m.id));
            const merged = new Map(
              (overlap ? prev.items : []).map((m) => [m.id, m]),
            );
            page.items.forEach((m) => merged.set(m.id, m));
            return {
              id,
              match,
              items: [...merged.values()].sort((a, b) =>
                Number(BigInt(b.sequence) - BigInt(a.sequence)),
              ),
              next: overlap ? prev.next : page.next_cursor,
              error: "",
            };
          });
          const newest = page.items[0];
          if (newest)
            await api("/matches/" + id + "/read", {
              method: "PUT",
              body: { message_id: newest.id },
              signal: controller.signal,
            });
        } catch (err) {
          if (!controller.signal.aborted)
            setState({
              id,
              match: null,
              items: [],
              next: null,
              error: message(err),
            });
        } finally {
          fetching = false;
        }
      }
      void poll();
      const timer = setInterval(() => {
        void poll();
      }, 5000);
      const subscription = AppState.addEventListener("change", (value) => {
        if (value === "active") void poll();
      });
      return () => {
        controller.abort();
        clearInterval(timer);
        subscription.remove();
      };
    }, [id, revision]),
  );
  async function more() {
    if (state.id !== id || !state.next || busy) return;
    setBusy(true);
    try {
      const page = await api<Page<Message>>(
        "/matches/" + id + "/messages?cursor=" + encodeURIComponent(state.next),
      );
      setState((prev) =>
        prev.id === id
          ? {
              ...prev,
              items: [
                ...new Map(
                  [...prev.items, ...page.items].map((m) => [m.id, m]),
                ).values(),
              ].sort((a, b) => Number(BigInt(b.sequence) - BigInt(a.sequence))),
              next: page.next_cursor,
              error: "",
            }
          : prev,
      );
    } catch (err) {
      setState((prev) => ({ ...prev, error: message(err) }));
    } finally {
      setBusy(false);
    }
  }
  return {
    ...(state.id === id
      ? state
      : { match: null, items: [], next: null, error: "" }),
    loading: state.id !== id,
    refresh,
    more,
    busy,
  };
}
