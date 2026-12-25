import { useState } from "react";
import { router, useLocalSearchParams } from "../../navigation";
import {
  Screen,
  Card,
  Body,
  Button,
  Notice,
  Loading,
} from "../../components/ui";
import { api, message } from "../../lib/api";
import { useResource } from "../../lib/useResource";
import { usePaged } from "../../lib/usePaged";
import { Community, Post } from "../../features/community/types";
import { Composer, PostCard } from "../../features/community/components";
export default function CommunityScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const detail = useResource<Community>(`/communities/${id}`, { live: true });
  const c = detail.data;
  const posts = usePaged<Post>(c?.joined ? `/communities/${id}/posts` : null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [leaving, setLeaving] = useState(false);
  async function membership() {
    setBusy(true);
    setError("");
    try {
      await api(`/communities/${id}/membership`, {
        method: c?.joined ? "DELETE" : "PUT",
      });
      setLeaving(false);
      await detail.refresh();
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <Screen
      title={c?.name ?? "Community"}
      subtitle={c?.description}
      onRefresh={posts.refresh}
      refreshing={posts.loading}
    >
      <Notice text={detail.error || error || posts.error} error />
      {detail.loading && <Loading />}
      {c && (
        <>
          <Card>
            <Body>{c.rules}</Body>
            <Body muted>
              {c.member_count} members · {c.status}
            </Body>
            {leaving && (
              <Body>
                Your posts and replies stay in the community. Manage them from
                “Your posts” in Profile.
              </Body>
            )}
            <Button
              title={
                c.joined
                  ? leaving
                    ? "Confirm leave community"
                    : "Leave community"
                  : "Join community"
              }
              secondary
              disabled={!c.joined && c.status !== "active"}
              busy={busy}
              onPress={() =>
                c.joined && !leaving ? setLeaving(true) : membership()
              }
            />
            {leaving && (
              <Button
                title="Stay in community"
                secondary
                onPress={() => setLeaving(false)}
              />
            )}
          </Card>
          {c.joined && c.status === "active" && (
            <Composer communityID={id} onPosted={posts.refresh} />
          )}
          {posts.loading && <Loading />}
          {c.joined && !posts.loading && !posts.items.length && (
            <Body muted>No posts yet. Yours could be the first.</Body>
          )}
          {posts.items.map((p) => (
            <PostCard key={p.id} post={p} refresh={posts.refresh} />
          ))}
          {posts.next && (
            <Button
              title="Load more"
              secondary
              busy={posts.busy}
              onPress={posts.more}
            />
          )}
        </>
      )}
      <Button
        title="Back to communities"
        secondary
        onPress={() => router.replace("/communities")}
      />
    </Screen>
  );
}
