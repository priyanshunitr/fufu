import {
  useCallback,
  useEffect,
  useMemo,
  useState,
  useSyncExternalStore,
} from "react";
import { useFocusEffect } from "../../navigation";
import { prefetchPhoto } from "../../platform/Image";
import { v4 as randomUUID } from "uuid";
import { api, photoSource, type Page } from "../../lib/api";
import { watchForeground } from "../../lib/foreground";
import type { DatingProfile } from "./types";
import { createDiscoveryQueue, DISCOVERY_LOOKAHEAD } from "./discoveryQueue";

export function useDiscoveryQueue() {
  const [queue] = useState(() =>
    createDiscoveryQueue({
      fetch: (signal, cursor) =>
        api<Page<DatingProfile>>(
          cursor
            ? "/discovery?cursor=" + encodeURIComponent(cursor)
            : "/discovery",
          { signal },
        ),
      resetPasses: (signal) =>
        api<void>("/me/passes", { method: "DELETE", signal }),
      save: (id, action) =>
        api<{ match_id: string | null }>("/dating-actions", {
          method: "POST",
          body: { target_id: id, action },
        }),
    }),
  );
  const state = useSyncExternalStore(
    queue.subscribe,
    queue.getSnapshot,
    queue.getSnapshot,
  );
  useFocusEffect(
    useCallback(() => {
      void queue.refresh();
      const stop = watchForeground(queue.sync);
      return () => {
        stop();
        queue.pause();
      };
    }, [queue]),
  );

  // Scope memory-only photo URLs to this visit. Cached private images are never reused
  // after a settings change, a block/report flow, or another account signing in.
  const photos = useMemo(() => {
    const scope = `${state.revision}-${randomUUID()}`;
    return {
      requested: new Set<string>(),
      source(id: string) {
        const source = photoSource(id);
        return { ...source, uri: source.uri + "?discovery=" + scope };
      },
    };
  }, [state.revision]);
  useEffect(() => {
    for (const person of state.items.slice(
      state.index,
      state.index + DISCOVERY_LOOKAHEAD + 1,
    )) {
      const id = person.photos[0];
      if (!id || photos.requested.has(id)) continue;
      photos.requested.add(id);
      const source = photos.source(id);
      prefetchPhoto(source);
    }
  }, [state.items, state.index, photos]);
  return { ...state, ...queue, photoSource: photos.source };
}
