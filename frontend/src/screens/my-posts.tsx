import { router } from "../navigation";
import { Screen, Body, Button, Notice, Loading } from "../components/ui";
import { usePaged } from "../lib/usePaged";
import { Post } from "../features/community/types";
import { PostCard } from "../features/community/components";
export default function MyPosts() {
  const posts = usePaged<Post>("/me/posts");
  return (
    <Screen
      title="Your posts."
      subtitle="You can manage your posts even after leaving a community."
    >
      <Notice text={posts.error} error />
      {posts.loading && <Loading />}
      {!posts.loading && !posts.items.length && (
        <Body muted>No posts yet.</Body>
      )}
      {posts.items.map((p) => (
        <PostCard key={p.id} post={p} refresh={posts.refresh} manage />
      ))}
      {posts.next && (
        <Button
          title="More posts"
          secondary
          busy={posts.busy}
          onPress={posts.more}
        />
      )}
      <Button title="Back" secondary onPress={() => router.back()} />
    </Screen>
  );
}
