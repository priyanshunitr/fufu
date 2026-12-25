import { useCallback, useEffect, useState } from "react";
import { useIsFocused } from "@react-navigation/native";
import { api, ApiError, message } from "./api";
import { watchForeground } from "./foreground";

export function useResource<T>(path: string | null, { live = false } = {}) {
  const focused = useIsFocused();
  const enabled = !live || focused;
  const [revision, setRevision] = useState(0);
  const [state, setState] = useState<{
    path: string | null;
    revision: number;
    data: T | null;
    error: string;
  }>({ path: null, revision: -1, data: null, error: "" });
  const refresh = useCallback(async () => {
    setRevision((v) => v + 1);
  }, []);
  // A successful edit supersedes any read started before the save.
  function acceptSaved(data: T) {
    setState({ path, revision: revision + 1, data, error: "" });
    setRevision(revision + 1);
  }
  useEffect(() => {
    if (!path || !enabled) return;
    const controller = new AbortController();
    let pending = false;
    const load = async () => {
      if (pending) return;
      pending = true;
      try {
        const data = await api<T>(path, { signal: controller.signal });
        if (controller.signal.aborted) return;
        setState((previous) => {
          // Keep list pages and form instances stable on unchanged responses.
          if (previous.path === path && previous.revision === revision &&
              !previous.error && JSON.stringify(previous.data) === JSON.stringify(data))
            return previous;
          return { path, revision, data, error: "" };
        });
      } catch (err) {
        if (controller.signal.aborted) return;
        const revoked = err instanceof ApiError && [401, 403, 404].includes(err.status);
        setState((previous) => ({
          path, revision, error: message(err),
          data: live && !revoked && previous.path === path ? previous.data : null,
        }));
      } finally {
        pending = false;
      }
    };
    void load();
    const stop = live ? watchForeground(load) : undefined;
    return () => {
      stop?.();
      controller.abort();
    };
  }, [path, revision, enabled, live]);
  const current = state.path === path && state.revision === revision;
  return {
    data: current ? state.data : null,
    loading: !!path && !current,
    error: current ? state.error : "",
    refresh,
    acceptSaved,
  };
}
