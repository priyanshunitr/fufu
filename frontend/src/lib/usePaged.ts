import { useCallback, useState } from "react";
import { useFocusEffect } from "../navigation";
import { api, message, Page } from "./api";
import { useResource } from "./useResource";
export function usePaged<T extends { id: string }>(path: string | null) {
  const first = useResource<Page<T>>(path);
  const [extra, setExtra] = useState<{
    first: Page<T> | null;
    items: T[];
    cursor: string | null;
  }>({ first: null, items: [], cursor: null });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const refresh = first.refresh;
  useFocusEffect(
    useCallback(() => {
      void refresh();
    }, [refresh]),
  );
  const current = extra.first === first.data;
  const items = [...(first.data?.items ?? []), ...(current ? extra.items : [])];
  const next = current ? extra.cursor : first.data?.next_cursor;
  async function more() {
    if (!path || !next || busy) return;
    setBusy(true);
    setError("");
    const base = first.data;
    try {
      const result = await api<Page<T>>(
        `${path}${path.includes("?") ? "&" : "?"}cursor=${encodeURIComponent(next)}`,
      );
      setExtra((prev) => ({
        first: base,
        items: [...(prev.first === base ? prev.items : []), ...result.items],
        cursor: result.next_cursor,
      }));
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return {
    items: [...new Map(items.map((i) => [i.id, i])).values()],
    next,
    more,
    busy,
    error: first.error || error,
    loading: first.loading,
    refresh: first.refresh,
  };
}
