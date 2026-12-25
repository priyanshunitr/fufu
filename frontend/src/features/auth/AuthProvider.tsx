import {
  createContext,
  PropsWithChildren,
  useCallback,
  useContext,
  useEffect,
  useRef,
  useState,
} from "react";
import { Platform } from "react-native";
import { getToken, setToken } from "../../platform/secureSession";
import { clearPhotoCache } from "../../platform/Image";
import { api, setCredentials, setUnauthorizedHandler } from "../../lib/api";
import { watchForeground } from "../../lib/foreground";

export type User = {
  id: string;
  email: string;
  display_name: string;
  bio: string;
  interests: string[];
  birth_date: string | null;
  onboarded: boolean;
  role: "member" | "moderator" | "admin";
  csrf_token: string;
  community_moderator: boolean;
};
export type AuthOptions = {
  mode: "local" | "password" | "email_code";
  email_code_required: boolean;
};
type Auth = {
  user: User | null;
  loading: boolean;
  error: string;
  refresh: () => Promise<User>;
  signIn: (email: string, code?: string) => Promise<User>;
  signInWithPassword: (email: string, password: string, register: boolean) => Promise<User>;
  signOut: () => Promise<void>;
  clearSession: () => void;
};
const AuthContext = createContext<Auth | null>(null);
let nativeToken: string | null = null;
async function storeToken(value: string | null) {
  nativeToken = value;
  if (Platform.OS !== "web") {
    await setToken(value);
  }
}
export function AuthProvider({ children }: PropsWithChildren) {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const latestRead = useRef(0);
  const clear = useCallback(() => {
    clearPhotoCache();
    setCredentials(null, null);
    setUser(null);
    void storeToken(null).catch(() => {});
  }, []);
  const refresh = useCallback(async () => {
    const read = ++latestRead.current;
    const value = await api<User>("/me");
    if (read !== latestRead.current) return value;
    setCredentials(nativeToken, value.csrf_token);
    setUser((current) => JSON.stringify(current) === JSON.stringify(value) ? current : value);
    return value;
  }, []);
  useEffect(() => {
    if (!user) return;
    let pending = false;
    return watchForeground(async () => {
      if (pending) return;
      pending = true;
      try {
        await refresh();
      } catch {
        // A 401 already clears the session. Retry connection errors next time.
      } finally {
        pending = false;
      }
    });
  }, [refresh, user]);
  useEffect(() => {
    let mounted = true;
    setUnauthorizedHandler(clear);
    void (async () => {
      try {
        nativeToken =
          Platform.OS === "web"
            ? null
            : await getToken();
        setCredentials(nativeToken, null);
        await refresh();
      } catch (err) {
        if (
          mounted &&
          !(err instanceof Error && "status" in err && err.status === 401)
        )
          setError(
            "Could not reconnect. Check your connection and sign in again.",
          );
      } finally {
        if (mounted) setLoading(false);
      }
    })();
    return () => {
      mounted = false;
      setUnauthorizedHandler(undefined);
    };
  }, [clear, refresh]);
  async function signIn(email: string, code?: string) {
    return startSession(
      code === undefined ? "/auth/local-sign-in" : "/auth/verify-code",
      { email, ...(code === undefined ? {} : { code }) },
    );
  }
  async function signInWithPassword(email: string, password: string, register: boolean) {
    return startSession(register ? "/auth/register" : "/auth/password-sign-in", { email, password });
  }
  async function startSession(path: string, body: Record<string, string>) {
    const result = await api<{ token?: string; csrf_token: string }>(path, {
      method: "POST",
      body: { ...body, client: Platform.OS === "web" ? "web" : "native" },
    });
    await storeToken(result.token ?? null);
    setCredentials(nativeToken, result.csrf_token);
    setError("");
    return refresh();
  }
  async function signOut() {
    await api("/auth/logout", { method: "POST" });
    clear();
  }
  return (
    <AuthContext.Provider
      value={{
        user,
        loading,
        error,
        refresh,
        signIn,
        signInWithPassword,
        signOut,
        clearSession: clear,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}
export function useAuth() {
  const value = useContext(AuthContext);
  if (!value) throw new Error("AuthProvider is missing");
  return value;
}
