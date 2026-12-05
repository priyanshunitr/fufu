import {
  useCallback,
  useEffect,
  useMemo,
  useState,
  useSyncExternalStore,
} from "react";
import { useFocusEffect } from "expo-router";
import { Image } from "expo-image";
import { randomUUID } from "expo-crypto";
import { api, photoSource, type Page } from "../../lib/api";
import type { DatingProfile } from "./types";
import { createDiscoveryQueue, DISCOVERY_LOOKAHEAD } from "./discoveryQueue";

export function useDiscoveryQueue() {
  const [queue] = useState(() =>
    createDiscoveryQueue({
      fetch: async (signal) =>
        (await api<Page<DatingProfile>>("/discovery", { signal })).items,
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
      return () => queue.pause();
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
    for (const person of state.items.slice(0, DISCOVERY_LOOKAHEAD + 1)) {
      const id = person.photos[0];
      if (!id || photos.requested.has(id)) continue;
      photos.requested.add(id);
      const source = photos.source(id);
      void Image.prefetch(source.uri, {
        headers: source.headers,
        cachePolicy: "memory",
      })
        .then((loaded) => {
          if (!loaded) photos.requested.delete(id);
        })
        .catch(() => {
          photos.requested.delete(id);
        });
    }
  }, [state.items, photos]);
  return { ...state, ...queue, photoSource: photos.source };
}
