import { useState } from "react";
import { router } from "../navigation";
import { Screen, Card, Body, Button, Field, Notice } from "../components/ui";
import { api, message } from "../lib/api";
import { usePaged } from "../lib/usePaged";
type Reply = { id: string; body: string };
function OwnReply({
  item,
  refresh,
}: {
  item: Reply;
  refresh: () => Promise<void>;
}) {
  const [body, setBody] = useState(item.body);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [confirm, setConfirm] = useState(false);
  async function act(method: string) {
    setBusy(true);
    try {
      await api(`/comments/${item.id}`, {
        method,
        body: method === "PATCH" ? { body } : undefined,
      });
      await refresh();
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <Card>
      <Field
        label="Your reply"
        value={body}
        onChangeText={setBody}
        multiline
        maxLength={1000}
      />
      <Notice text={error} error />
      <Button title="Save reply" busy={busy} onPress={() => act("PATCH")} />
      <Button
        title={confirm ? "Confirm deletion" : "Delete reply"}
        secondary
        disabled={busy}
        onPress={() => (confirm ? act("DELETE") : setConfirm(true))}
      />
    </Card>
  );
}
export default function MyReplies() {
  const replies = usePaged<Reply>("/me/comments");
  return (
    <Screen
      title="Your replies."
      subtitle="Manage your replies, including communities you have left."
    >
      <Notice text={replies.error} error />
      {!replies.loading && !replies.items.length && (
        <Body muted>No replies yet.</Body>
      )}
      {replies.items.map((item) => (
        <OwnReply key={item.id} item={item} refresh={replies.refresh} />
      ))}
      {replies.next && (
        <Button
          title="More replies"
          secondary
          onPress={replies.more}
          busy={replies.busy}
        />
      )}
      <Button title="Back" secondary onPress={() => router.back()} />
    </Screen>
  );
}
