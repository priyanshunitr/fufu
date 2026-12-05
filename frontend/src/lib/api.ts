import { Platform } from "react-native";

export const API_URL = (
  process.env.EXPO_PUBLIC_API_URL ||
  (Platform.OS === "android" ? "http://10.0.2.2:8080" : "http://localhost:8080")
).replace(/\/+$/, "");

let bearer: string | null = null;
let csrf: string | null = null;
let generation = 0;
let onUnauthorized: (() => void) | undefined;
export function setCredentials(token: string | null, csrfToken: string | null) {
  if (token !== bearer || csrfToken !== csrf) generation++;
  bearer = token;
  csrf = csrfToken;
}
export function setUnauthorizedHandler(handler?: () => void) {
  onUnauthorized = handler;
}
export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
  ) {
    super(message);
  }
}
export async function api<T>(
  path: string,
  options: { method?: string; body?: unknown; signal?: AbortSignal } = {},
): Promise<T> {
  const started = generation;
  const controller = new AbortController();
  const abort = () => controller.abort();
  options.signal?.addEventListener("abort", abort, { once: true });
  if (options.signal?.aborted) controller.abort();
  const timeout = setTimeout(abort, 15000);
  const multipart = options.body instanceof FormData;
  const headers: Record<string, string> = {};
  if (options.body !== undefined && !multipart)
    headers["Content-Type"] = "application/json";
  if (bearer) headers.Authorization = `Bearer ${bearer}`;
  if (csrf) headers["X-CSRF-Token"] = csrf;
  try {
    const response = await fetch(`${API_URL}/api/v1${path}`, {
      method: options.method ?? "GET",
      headers,
      credentials: "include",
      signal: controller.signal,
      body:
        options.body === undefined
          ? undefined
          : multipart
            ? (options.body as FormData)
            : JSON.stringify(options.body),
    });
    if (started !== generation)
      throw new Error("Your session changed. Please try again.");
    if (response.status === 204) return undefined as T;
    const data = await response.json();
    if (!response.ok) {
      if (response.status === 401) onUnauthorized?.();
      throw new ApiError(
        response.status,
        data.error?.code ?? "request_failed",
        data.error?.message ?? "Could not complete this request.",
      );
    }
    return data as T;
  } catch (error) {
    if (error instanceof Error && error.name === "AbortError")
      throw new Error(
        "The request timed out or was cancelled. Please try again.",
      );
    throw error;
  } finally {
    clearTimeout(timeout);
    options.signal?.removeEventListener("abort", abort);
  }
}
export function photoSource(id: string) {
  return {
    uri: `${API_URL}/api/v1/media/${id}`,
    headers: bearer ? { Authorization: `Bearer ${bearer}` } : undefined,
  };
}
export function message(error: unknown) {
  return error instanceof Error
    ? error.message
    : "Something went wrong. Please try again.";
}
export type Page<T> = { items: T[]; next_cursor: string | null };

export async function checkConnection(): Promise<void> {
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), 5000);

  try {
    const response = await fetch(`${API_URL}/health/ready`, {
      signal: controller.signal,
    });

    if (!response.ok) {
      throw new Error(
        response.status === 503
          ? "The API is running, but PostgreSQL is unavailable."
          : `The API returned HTTP ${response.status}.`,
      );
    }

    const result = await response.json();
    if (result.status !== "ok" || result.database !== "connected") {
      throw new Error("The API returned an unexpected health response.");
    }
  } finally {
    clearTimeout(timeout);
  }
}
