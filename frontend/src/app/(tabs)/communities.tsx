import { useState } from "react";
import { router } from "expo-router";
import {
  Screen,
  Card,
  Body,
  Button,
  Label,
  Notice,
  Loading,
} from "../../components/ui";
import { Page } from "../../lib/api";
import { useResource } from "../../lib/useResource";
import { usePaged } from "../../lib/usePaged";
import { Community, Post } from "../../features/community/types";
import { PostCard } from "../../features/community/components";
export default function Communities() {
  const [explore, setExplore] = useState(false);
  const directory = useResource<Page<Community>>("/communities");
  const [filter, setFilter] = useState("");
  const feed = usePaged<Post>(
    `/feed${filter ? "?community_id=" + filter : ""}`,
  );
  async function refresh() {
    await Promise.all([directory.refresh(), feed.refresh()]);
  }
  return (
    <Screen
      title="Find your people."
      subtitle="A good conversation starts with something in common."
      onRefresh={refresh}
      refreshing={feed.loading}
    >
      <Button
        title="Your notifications"
        secondary
        onPress={() => router.push("/notifications")}
      />
      <Button
        title={explore ? "Show your feed" : "Explore communities"}
        secondary
        onPress={() => {
          setExplore((v) => !v);
          void directory.refresh();
        }}
      />
      {explore && (
        <>
          <Label>Explore your interests</Label>
          <Notice text={directory.error} error />
          {directory.loading && <Loading />}
          {directory.data?.items.map((c) => (
            <Card key={c.id}>
              <Label>
                {c.name} {c.joined ? "· Joined" : ""}
              </Label>
              <Body muted>{c.description}</Body>
              <Body muted>{c.member_count} members</Body>
              <Button
                title={`Open ${c.name}`}
                secondary
                onPress={() => router.push(`/community/${c.id}`)}
              />
              {c.joined && (
                <Button
                  title="Show in feed"
                  secondary
                  onPress={() => setFilter(c.id)}
                />
              )}
            </Card>
          ))}
        </>
      )}
      <Label>{filter ? "Community feed" : "Your joined communities"}</Label>
      {!!filter && (
        <Button
          title="Show all joined communities"
          secondary
          onPress={() => setFilter("")}
        />
      )}
      <Notice text={feed.error} error />
      {feed.loading ? (
        <Loading />
      ) : (
        !feed.items.length && (
          <Card>
            <Body>
              It’s quiet here. Join a community and start a discussion.
            </Body>
          </Card>
        )
      )}
      {feed.items.map((p) => (
        <PostCard key={p.id} post={p} refresh={feed.refresh} />
      ))}
      {feed.next && (
        <Button
          title="Load more posts"
          secondary
          busy={feed.busy}
          onPress={feed.more}
        />
      )}
      <Button title="Refresh feed" secondary onPress={refresh} />
    </Screen>
  );
}
