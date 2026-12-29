export const tabNames = [
  "discover",
  "communities",
  "likes",
  "chats",
  "profile",
] as const;
export const screenNames = [
  "index",
  "sign-in",
  "onboarding",
  "onboarding-dating",
  "account",
  "admin",
  "admin-support",
  "admin-tools",
  "change-password",
  "dating-settings",
  "delete-account",
  "my-posts",
  "my-replies",
  "notification-settings",
  "notifications",
  "photos",
  "privacy",
  "report",
  "rules",
  "support",
  "chat",
  "community",
  "dating-profile",
  "post",
] as const;
export type Destination =
  | string
  | { pathname: string; params?: Record<string, string | undefined> };
export function resolveDestination(destination: Destination) {
  const raw =
    typeof destination === "string" ? destination : destination.pathname;
  const [path, query] = raw.replace(/^\/\(tabs\)/, "").split("?");
  const parts = path.split("/").filter(Boolean);
  const name = parts[0] || "index";
  const params: Record<string, string | undefined> = Object.fromEntries(
    new URLSearchParams(query),
  );
  if (["chat", "community", "dating-profile", "post"].includes(name)) {
    if (parts[1] && parts[1] !== "[id]")
      params.id = decodeURIComponent(parts[1]);
    if (parts.length > 2) throw new Error(`Unknown route: ${raw}`);
  } else if (parts.length > 1) throw new Error(`Unknown route: ${raw}`);
  if (typeof destination !== "string")
    Object.assign(params, destination.params);
  if ((tabNames as readonly string[]).includes(name))
    return { name: "tabs", params: { screen: name, params } };
  if (!(screenNames as readonly string[]).includes(name))
    throw new Error(`Unknown route: ${raw}`);
  return { name, params };
}
