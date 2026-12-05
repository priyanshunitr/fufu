import { useState } from "react";
import { router } from "expo-router";
import { randomUUID } from "expo-crypto";
import { Card, Body, Button, Field, Notice, Label } from "../../components/ui";
import { api, message } from "../../lib/api";
import { Post } from "./types";
export function PostCard({
  post,
  refresh,
  manage = false,
}: {
  post: Post;
  refresh: () => Promise<void>;
  manage?: boolean;
}) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [editing, setEditing] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [title, setTitle] = useState(post.title);
  const [body, setBody] = useState(post.body);
  async function act(method: string, suffix = "", data?: unknown) {
    setBusy(true);
    setError("");
    try {
      await api(`/posts/${post.id}${suffix}`, { method, body: data });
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
        {post.community_name} · {post.author_name}
      </Label>
      <Body muted>
        {new Date(post.created_at).toLocaleString()}
        {post.updated_at && post.updated_at !== post.created_at ? " · Edited" : ""}
      </Body>
      {editing ? (
        <>
          <Field
            label="Title"
            value={title}
            onChangeText={setTitle}
            maxLength={120}
          />
          <Field
            label="Post"
            value={body}
            onChangeText={setBody}
            multiline
            maxLength={4000}
          />
          <Button
            title="Save changes"
            busy={busy}
            onPress={() => act("PATCH", "", { title, body })}
          />
          <Button
            title="Cancel editing"
            secondary
            onPress={() => setEditing(false)}
          />
        </>
      ) : (
        <>
          {!!post.title && <Label>{post.title}</Label>}
          <Body>{post.body}</Body>
        </>
      )}
      <Notice text={error} error />
      {!manage && (
        <>
          <Button
            title={`${post.reacted ? "Liked" : "Like"} · ${post.reaction_count}`}
            secondary
            disabled={busy}
            onPress={() => act(post.reacted ? "DELETE" : "PUT", "/reaction")}
          />
          <Button
            title={`Discussion · ${post.comment_count} replies`}
            secondary
            onPress={() => router.push(`/post/${post.id}`)}
          />
        </>
      )}
      {post.is_owner ? (
        <>
          <Button
            title="Edit post"
            secondary
            onPress={() => setEditing(true)}
          />
          <Button
            title={deleting ? "Confirm delete post" : "Delete post"}
            secondary
            disabled={busy}
            onPress={() => (deleting ? act("DELETE") : setDeleting(true))}
          />
          {deleting && (
            <Button
              title="Keep post"
              secondary
              onPress={() => setDeleting(false)}
            />
          )}
        </>
      ) : (
        <Button
          title="Report or block"
          secondary
          onPress={() =>
            router.push({
              pathname: "/report",
              params: { post_id: post.id, user_id: post.author_id },
            })
          }
        />
      )}
    </Card>
  );
}
export function Composer({
  communityID,
  onPosted,
}: {
  communityID: string;
  onPosted: () => Promise<void>;
}) {
  const [title, setTitle] = useState("");
  const [body, setBody] = useState("");
  const [id, setID] = useState(randomUUID);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  async function post() {
    setBusy(true);
    setError("");
    try {
      await api(`/communities/${communityID}/posts`, {
        method: "POST",
        body: { title, body, client_id: id },
      });
      setBody("");
      setTitle("");
      setID(randomUUID());
      await onPosted();
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <Card>
      <Label>Start something worth talking about.</Label>
      <Field
        label="Title (optional)"
        value={title}
        onChangeText={(v) => {
          setTitle(v);
          setID(randomUUID());
        }}
        maxLength={120}
      />
      <Field
        label="Share an idea or ask a question"
        value={body}
        onChangeText={(v) => {
          setBody(v);
          setID(randomUUID());
        }}
        multiline
        maxLength={4000}
      />
      <Notice text={error} error />
      <Button
        title="Post to community"
        onPress={post}
        busy={busy}
        disabled={!body.trim()}
      />
    </Card>
  );
}
