import { useState } from "react";
import {
  useWindowDimensions,
  Pressable,
  ScrollView,
  StyleSheet,
  Text,
  View,
} from "react-native";
import { Ionicons } from "@react-native-vector-icons/ionicons/static";
import { router } from "../../navigation";
import {
  Screen,
  EmptyState,
  SectionTabs,
  AppHeader,
  Button,
  Notice,
  Loading,
  IconName,
} from "../../components/ui";
import { Page } from "../../lib/api";
import { useResource } from "../../lib/useResource";
import { usePaged } from "../../lib/usePaged";
import { Community, Post } from "../../features/community/types";
import { PostCard } from "../../features/community/components";
import { colors as c, type } from "../../theme";
const categoryIcons: Record<string, IconName> = {
  developers: "code-slash",
  designers: "color-palette",
  photography: "camera",
  music: "musical-notes",
  gaming: "game-controller",
  sports: "basketball",
};
export default function Communities() {
  const { width, fontScale } = useWindowDimensions();
  const narrow = width < 380 || fontScale > 1.15;
  const [explore, setExplore] = useState(true);
  const directory = useResource<Page<Community>>("/communities", {
    live: true,
  });
  const [filter, setFilter] = useState("");
  const feed = usePaged<Post>(
    explore ? null : "/feed" + (filter ? "?community_id=" + filter : ""),
  );
  async function refresh() {
    await Promise.all([directory.refresh(), feed.refresh()]);
  }
  return (
    <Screen
      title="Explore"
      header={<AppHeader title="Explore" />}
      onRefresh={refresh}
      refreshing={explore ? directory.loading : feed.loading}
    >
      <SectionTabs
        labels={["Communities", "For you"]}
        selected={explore ? 0 : 1}
        select={(i) => {
          setExplore(i === 0);
          void refresh();
        }}
      />
      {explore ? (
        <>
          <Notice text={directory.error} error />
          {!!directory.error && (
            <Button title="Retry" secondary onPress={refresh} />
          )}
          {directory.loading && <Loading />}
          {!directory.loading &&
            !directory.error &&
            !directory.data?.items.length && (
              <EmptyState
                title="No communities yet"
                detail="Check back soon to find a group to join."
                icon="people-outline"
              >
                <Button title="Check again" secondary onPress={refresh} />
              </EmptyState>
            )}
          <View style={styles.grid}>
            {directory.data?.items.map((item, index) => {
              const [background, ink, art] = palette[index % palette.length];
              return (
                <Pressable
                  key={item.id}
                  accessibilityRole="button"
                  accessibilityLabel={"Open " + item.name}
                  accessibilityHint={
                    (item.joined ? "Joined, " : "") +
                    item.member_count +
                    " members"
                  }
                  onPress={() => router.push("/community/" + item.id)}
                  style={({ pressed }) => [
                    styles.tile,
                    narrow && styles.compact,
                    {
                      backgroundColor: background,
                      opacity: pressed ? 0.8 : 1,
                    },
                  ]}
                >
                  <View pointerEvents="none" style={!narrow && styles.art}>
                    <Ionicons
                      name={categoryIcons[item.slug] ?? "people"}
                      color={art}
                      size={narrow ? 44 : 72}
                    />
                  </View>
                  <View style={narrow ? styles.trailing : styles.top}>
                    {item.joined && !narrow ? (
                      <Ionicons
                        name="checkmark-circle"
                        size={22}
                        color={ink}
                        accessibilityLabel="Joined"
                      />
                    ) : (
                      <View />
                    )}
                    <Ionicons
                      name="arrow-up"
                      size={20}
                      color={ink}
                      style={{ transform: [{ rotate: "45deg" }] }}
                    />
                  </View>
                  <View style={{ gap: 3, ...(narrow ? { flex: 1 } : {}) }}>
                    <Text style={[styles.tileTitle, { color: ink }]}>
                      {item.name}
                    </Text>
                    <Text style={[styles.tileSub, { color: ink }]}>
                      {item.joined ? "Joined · " : ""}
                      {item.member_count} members
                    </Text>
                  </View>
                </Pressable>
              );
            })}
          </View>
          <Button
            title="See your community feed"
            variant="text"
            onPress={() => setExplore(false)}
          />
        </>
      ) : (
        <>
          <ScrollView
            horizontal
            showsHorizontalScrollIndicator={false}
            contentContainerStyle={{ gap: 8 }}
          >
            {[
              { id: "", name: "All communities" },
              ...(directory.data?.items.filter((x) => x.joined) ?? []),
            ].map((item) => (
              <Pressable
                accessibilityRole="button"
                accessibilityState={{ selected: filter === item.id }}
                key={item.id}
                onPress={() => setFilter(item.id)}
                style={[
                  styles.chip,
                  filter === item.id && {
                    backgroundColor: c.sage,
                    borderColor: c.primary,
                  },
                ]}
              >
                <Text
                  style={{
                    color: filter === item.id ? c.primary : c.muted,
                    fontWeight: "600",
                  }}
                >
                  {item.name}
                </Text>
              </Pressable>
            ))}
          </ScrollView>
          <Notice text={feed.error} error />
          {feed.loading && <Loading />}
          {!!feed.error && <Button title="Retry" onPress={refresh} secondary />}
          {!feed.loading && !feed.error && !feed.items.length && (
            <EmptyState
              icon="chatbubbles-outline"
              title="No posts here yet"
              detail="Join a community to see its discussions here."
            >
              <Button
                title="Explore communities"
                onPress={() => setExplore(true)}
              />
            </EmptyState>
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
        </>
      )}
    </Screen>
  );
}

const palette = [
  [c.ink, "white", c.orange],
  [c.orange, c.ink, c.ink],
  ["#FFE5CF", c.ink, "#AC4100"],
  ["#F1EFEA", c.ink, c.ink],
  ["#FFB870", c.ink, c.ink],
  ["#282724", "white", "#FFAF6C"],
];
const styles = StyleSheet.create({
  grid: { flexDirection: "row", flexWrap: "wrap", gap: 12, paddingTop: 4 },
  tile: {
    flexBasis: "46%",
    flexGrow: 1,
    maxWidth: 244,
    minHeight: 180,
    justifyContent: "space-between",
    overflow: "hidden",
    padding: 14,
    borderRadius: 16,
  },
  compact: {
    flexBasis: "100%",
    minHeight: 90,
    maxWidth: "100%",
    flexDirection: "row",
    gap: 16,
    alignItems: "center",
    paddingRight: 44,
  },
  trailing: { position: "absolute", right: 16, alignSelf: "center" },
  art: {
    position: "absolute",
    top: 28,
    alignSelf: "center",
    transform: [{ rotate: "-12deg" }],
  },
  top: {
    flexDirection: "row",
    justifyContent: "space-between",
    marginBottom: 70,
  },
  tileTitle: { ...type.section, fontSize: 17 },
  tileSub: { fontSize: 13, lineHeight: 18, fontWeight: "500" },
  chip: {
    minHeight: 44,
    borderBottomWidth: 1,
    borderColor: c.line,
    paddingHorizontal: 12,
    justifyContent: "center",
    borderRadius: 8,
  },
});
