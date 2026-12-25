import { useState } from "react";
import { router, useLocalSearchParams } from "../../navigation";
import { v4 as randomUUID } from "uuid";
import {
  Screen,
  Card,
  Body,
  Label,
  Button,
  Field,
  Notice,
  Loading,
} from "../../components/ui";
import { api, message } from "../../lib/api";
import { useResource } from "../../lib/useResource";
import { usePaged } from "../../lib/usePaged";
import { Post, Comment } from "../../features/community/types";
import { PostCard } from "../../features/community/components";
function Reply({
  item,
  refresh,
  reply,
}: {
  item: Comment;
  refresh: () => Promise<void>;
  reply: (id: string) => void;
}) {
  const [body, setBody] = useState(item.body);
  const [editing, setEditing] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  async function act(method: string) {
    setBusy(true);
    setError("");
    try {
      await api(`/comments/${item.id}`, {
        method,
        body: method === "PATCH" ? { body } : undefined,
      });
      setEditing(false);
      await refresh();
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <Card>
      <Label>
        {item.author_name}
        {item.parent_id ? " · Thread reply" : ""}
      </Label>
      <Body muted>
        {new Date(item.created_at).toLocaleString()}
        {item.updated_at && item.updated_at !== item.created_at ? " · Edited" : ""}
      </Body>
      {item.parent_preview && (
        <Body muted>
          In reply to {item.parent_preview.author_name}:{" "}
          {item.parent_preview.body}
        </Body>
      )}
      {item.status !== "active" ? (
        <Body muted>This reply was removed.</Body>
      ) : (
        <>
          {editing ? (
            <>
              <Field
                label="Edit reply"
                value={body}
                onChangeText={setBody}
                multiline
                maxLength={1000}
              />
              <Button
                title="Save reply"
                busy={busy}
                onPress={() => act("PATCH")}
              />
            </>
          ) : (
            <Body>{item.body}</Body>
          )}
          {!item.parent_id && (
            <Button
              title="Reply to this comment"
              secondary
              onPress={() => reply(item.id)}
            />
          )}
          {item.is_owner ? (
            <>
              <Button
                title="Edit reply"
                secondary
                onPress={() => setEditing((v) => !v)}
              />
              <Button
                title={deleting ? "Confirm delete reply" : "Delete reply"}
                disabled={busy}
                secondary
                onPress={() => (deleting ? act("DELETE") : setDeleting(true))}
              />
            </>
          ) : (
            <Button
              title="Report or block"
              secondary
              onPress={() =>
                router.push({
                  pathname: "/report",
                  params: {
                    comment_id: item.id,
                    user_id: item.author_id ?? "",
                  },
                })
              }
            />
          )}
        </>
      )}
      <Notice text={error} error />
    </Card>
  );
}
export default function Discussion() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const post = useResource<Post>(`/posts/${id}`, { live: true });
  const replies = usePaged<Comment>(`/posts/${id}/comments`);
  const [body, setBody] = useState("");
  const [parent, setParent] = useState("");
  const [clientID, setClientID] = useState(() => randomUUID());
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  async function refresh() {
    await Promise.all([post.refresh(), replies.refresh()]);
  }
  async function send() {
    setBusy(true);
    setError("");
    try {
      await api(`/posts/${id}/comments`, {
        method: "POST",
        body: { body, parent_id: parent, client_id: clientID },
      });
      setBody("");
      setParent("");
      setClientID(randomUUID());
      await refresh();
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <Screen
      title="Keep the conversation going."
      onRefresh={refresh}
      refreshing={replies.loading}
    >
      <Notice text={post.error || replies.error || error} error />
      {post.loading && <Loading />}
      {post.data && (
        <>
          <PostCard post={post.data} refresh={refresh} />
          <Card>
            {!!parent && (
              <>
                <Body>
                  Replying to{" "}
                  {replies.items.find((c) => c.id === parent)?.author_name ??
                    "a comment"}
                </Body>
                <Button
                  title="Reply to the post instead"
                  secondary
                  onPress={() => {
                    setParent("");
                    setClientID(randomUUID());
                  }}
                />
              </>
            )}
            <Field
              label="Your reply"
              value={body}
              onChangeText={(v) => {
                setBody(v);
                setClientID(randomUUID());
              }}
              multiline
              maxLength={1000}
            />
            <Button
              title="Send reply"
              onPress={send}
              busy={busy}
              disabled={!body.trim()}
            />
          </Card>
        </>
      )}
      {replies.items.map((item) => (
        <Reply
          key={item.id}
          item={item}
          refresh={refresh}
          reply={(id) => {
            setParent(id);
            setClientID(randomUUID());
          }}
        />
      ))}
      {replies.next && (
        <Button
          title="Older replies"
          secondary
          busy={replies.busy}
          onPress={replies.more}
        />
      )}
      <Button title="Back" secondary onPress={() => router.back()} />
    </Screen>
  );
}
