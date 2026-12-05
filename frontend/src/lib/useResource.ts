import { useCallback, useEffect, useState } from "react";
import { api, message } from "./api";
export function useResource<T>(path: string | null) {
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
  useEffect(() => {
    if (!path) return;
    const controller = new AbortController();
    void api<T>(path, { signal: controller.signal })
      .then((data) => {
        if (!controller.signal.aborted)
          setState({ path, revision, data, error: "" });
      })
      .catch((err) => {
        if (!controller.signal.aborted)
          setState({ path, revision, data: null, error: message(err) });
      });
    return () => controller.abort();
  }, [path, revision]);
  const current = state.path === path && state.revision === revision;
  return {
    data: current ? state.data : null,
    loading: !!path && !current,
    error: current ? state.error : "",
    refresh,
  };
}
