import { useState } from "react";
import { Pressable, Text, View } from "react-native";
import { Ionicons } from "@react-native-vector-icons/ionicons/static";
import { colors as c } from "../../theme";
import { router } from "../../navigation";
import { v4 as randomUUID } from "uuid";
import {
  Card,
  Body,
  Button,
  Field,
  Notice,
  Label,
  IconButton,
} from "../../components/ui";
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
  const [menu, setMenu] = useState(manage);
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
      <View style={{ flexDirection: "row", alignItems: "center", gap: 10 }}>
        <View
          style={{
            width: 38,
            height: 38,
            borderRadius: 19,
            alignItems: "center",
            justifyContent: "center",
            backgroundColor: c.sage,
          }}
        >
          <Ionicons name="people" size={21} color={c.primary} />
        </View>
        <View style={{ flex: 1, gap: 3 }}>
          <Label>{post.author_name}</Label>
          <Text style={{ color: c.muted, fontSize: 12 }}>
            {post.community_name}
          </Text>
        </View>
        <IconButton
          icon="ellipsis-horizontal"
          label="Post options"
          onPress={() => setMenu((v) => !v)}
        />
      </View>
      <Text style={{ color: c.muted, fontSize: 12, lineHeight: 18 }}>
        {new Date(post.created_at).toLocaleString()}
        {post.updated_at && post.updated_at !== post.created_at
          ? " · Edited"
          : ""}
      </Text>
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
          {!!post.title && (
            <Text
              style={{
                fontSize: 18,
                lineHeight: 24,
                fontWeight: "500",
                color: c.ink,
              }}
            >
              {post.title}
            </Text>
          )}
          <Body>{post.body}</Body>
        </>
      )}
      <Notice text={error} error />
      {!manage && (
        <View
          style={{
            flexDirection: "row",
            gap: 22,
            borderTopWidth: 1,
            borderTopColor: c.line,
            paddingTop: 4,
          }}
        >
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={`${post.reacted ? "Liked" : "Like"} · ${post.reaction_count}`}
            disabled={busy}
            onPress={() => act(post.reacted ? "DELETE" : "PUT", "/reaction")}
            style={{
              minHeight: 48,
              flexDirection: "row",
              alignItems: "center",
              gap: 7,
            }}
          >
            <Ionicons
              name={post.reacted ? "heart" : "heart-outline"}
              color={post.reacted ? c.primary : c.muted}
              size={22}
            />
            <Text style={{ color: c.muted }}>{post.reaction_count}</Text>
          </Pressable>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={`Discussion · ${post.comment_count} replies`}
            onPress={() => router.push(`/post/${post.id}`)}
            style={{
              minHeight: 48,
              flexDirection: "row",
              alignItems: "center",
              gap: 7,
            }}
          >
            <Ionicons name="chatbubble-outline" color={c.muted} size={21} />
            <Text style={{ color: c.muted }}>{post.comment_count} replies</Text>
          </Pressable>
        </View>
      )}
      {menu &&
        (post.is_owner ? (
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
        ))}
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
  const [id, setID] = useState(() => randomUUID());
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
