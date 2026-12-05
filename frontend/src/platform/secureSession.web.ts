// Web sessions remain HttpOnly cookies; never persist bearer tokens in browser storage.
export async function getToken(): Promise<string | null> {
  return null;
}
export async function setToken(_token: string | null) {}
