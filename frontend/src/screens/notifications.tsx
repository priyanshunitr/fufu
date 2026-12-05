import { useState } from "react";
import { router } from "../navigation";
import { Screen, Card, Body, Button, Notice, Loading } from "../components/ui";
import { api, message } from "../lib/api";
import { usePaged } from "../lib/usePaged";
export default function Notifications() {
  const feed = usePaged<{
    id: string;
    kind: string;
    post_id: string | null;
    match_id: string | null;
    read: boolean;
    created_at: string;
  }>("/notifications");
  const [error, setError] = useState("");
  async function open(id: string, post: string | null, match: string | null) {
    try {
      await api(`/notifications/${id}/read`, { method: "PUT" });
      await feed.refresh();
      if (post) router.push(`/post/${post}`);
      else if (match) router.push("/chat/" + match);
    } catch (err) {
      setError(message(err));
    }
  }
  return (
    <Screen
      title="You’re part of the conversation."
      onRefresh={feed.refresh}
      refreshing={feed.loading}
    >
      <Notice text={error || feed.error} error />
      {feed.loading && <Loading />}
      {!feed.loading && !feed.items.length && (
        <Body muted>You’re all caught up.</Body>
      )}
      {feed.items.map((n) => (
        <Card key={n.id}>
          <Body>
            {n.kind === "reply"
              ? "Someone replied to your discussion."
              : n.kind === "message"
                ? "You have a new message."
                : n.kind === "match"
                  ? "You have a new mutual match."
                  : n.kind === "warning"
                    ? "A moderator issued a community warning. Please review the rules."
                    : "You have a new update."}
          </Body>
          <Body muted>
            {new Date(n.created_at).toLocaleString()} ·{" "}
            {n.read ? "Read" : "New"}
          </Body>
          <Button
            title={
              n.post_id
                ? "Open discussion"
                : n.match_id
                  ? "Open conversation"
                  : "Mark read"
            }
            secondary
            onPress={() => open(n.id, n.post_id, n.match_id)}
          />
        </Card>
      ))}
      {feed.next && (
        <Button
          title="Older notifications"
          secondary
          onPress={feed.more}
          busy={feed.busy}
        />
      )}
      <Button title="Back" secondary onPress={() => router.back()} />
    </Screen>
  );
}
