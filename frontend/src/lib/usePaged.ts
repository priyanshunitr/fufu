import { useState } from "react";
import { api, message, Page } from "./api";
import { useResource } from "./useResource";
export function usePaged<T extends { id: string }>(path: string | null) {
  const first = useResource<Page<T>>(path, { live: true });
  const [extra, setExtra] = useState<{
    path: string | null;
    firstCursor: string | null;
    items: T[];
    cursor: string | null;
  }>({ path: null, firstCursor: null, items: [], cursor: null });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  // Changes to unread counts or reactions don't invalidate later pages.
  const current = extra.path === path && extra.firstCursor === first.data?.next_cursor;
  const items = [...(first.data?.items ?? []), ...(current ? extra.items : [])];
  const next = current ? extra.cursor : first.data?.next_cursor;
  async function more() {
    if (!path || !next || busy) return;
    setBusy(true);
    setError("");
    const firstCursor = first.data?.next_cursor ?? null;
    try {
      const result = await api<Page<T>>(
        `${path}${path.includes("?") ? "&" : "?"}cursor=${encodeURIComponent(next)}`,
      );
      setExtra((prev) => ({
        path,
        firstCursor,
        items: [
          ...(prev.path === path && prev.firstCursor === firstCursor ? prev.items : []),
          ...result.items,
        ],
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
