import { useState } from "react";
import { Pressable, ScrollView, StyleSheet, Text, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { router } from "expo-router";
import {
  Screen,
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
import { colors as c } from "../../theme";
const categoryIcons: Record<string, IconName> = {
  developers: "code-slash",
  designers: "color-palette",
  photography: "camera",
  music: "musical-notes",
  gaming: "game-controller",
  sports: "fitness",
};
const categoryColors = [
  "#E85175",
  "#8961C8",
  "#E6A13B",
  "#379CA5",
  "#627ACB",
  "#639C68",
];
export default function Communities() {
  const [explore, setExplore] = useState(true);
  const directory = useResource<Page<Community>>("/communities");
  const [filter, setFilter] = useState("");
  const feed = usePaged<Post>(
    "/feed" + (filter ? "?community_id=" + filter : ""),
  );
  async function refresh() {
    await Promise.all([directory.refresh(), feed.refresh()]);
  }
  return (
    <Screen
      title="Explore"
      header={<AppHeader />}
      onRefresh={refresh}
      refreshing={explore ? directory.loading : feed.loading}
    >
      <View style={styles.tabs}>
        {["Explore", "For you"].map((label, i) => (
          <Pressable
            accessibilityRole="tab"
            accessibilityState={{ selected: explore === (i === 0) }}
            key={label}
            style={[styles.tab, explore === (i === 0) && styles.selected]}
            onPress={() => {
              setExplore(i === 0);
              void refresh();
            }}
          >
            <Text
              style={[
                styles.tabText,
                explore === (i === 0) && { color: c.primary },
              ]}
            >
              {label}
            </Text>
          </Pressable>
        ))}
      </View>
      {explore ? (
        <>
          <Text style={styles.title}>Find your people</Text>
          <Text style={styles.subtitle}>
            Good things start with something in common.
          </Text>
          <Notice text={directory.error} error />
          {directory.loading && <Loading />}
          <View style={styles.grid}>
            {directory.data?.items.map((item, i) => (
              <Pressable
                key={item.id}
                accessibilityRole="button"
                accessibilityLabel={"Open " + item.name}
                onPress={() => router.push("/community/" + item.id)}
                style={({ pressed }) => [
                  styles.tile,
                  {
                    backgroundColor: categoryColors[i % categoryColors.length],
                    opacity: pressed ? 0.8 : 1,
                  },
                ]}
              >
                <Ionicons
                  name={categoryIcons[item.slug] ?? "people"}
                  color="white"
                  size={38}
                />
                <View style={{ gap: 7 }}>
                  <Text style={styles.tileTitle}>{item.name}</Text>
                  <Text style={styles.tileSub}>
                    {item.joined ? "Joined · " : ""}
                    {item.member_count} members
                  </Text>
                </View>
                <Ionicons
                  name="arrow-forward"
                  size={20}
                  color="white"
                  style={{ position: "absolute", top: 17, right: 14 }}
                />
              </Pressable>
            ))}
          </View>
          <Button
            title="See your community feed"
            secondary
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
          {!feed.loading && !feed.items.length && (
            <View style={{ paddingVertical: 35, gap: 16 }}>
              <Text style={styles.title}>Make the first move</Text>
              <Text style={styles.subtitle}>
                Join a community and start a discussion.
              </Text>
              <Button
                title="Explore communities"
                onPress={() => setExplore(true)}
              />
            </View>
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
const styles = StyleSheet.create({
  tabs: {
    flexDirection: "row",
    borderBottomWidth: 1,
    borderBottomColor: c.line,
    marginBottom: 3,
  },
  tab: { flex: 1, alignItems: "center", paddingBottom: 14 },
  selected: { borderBottomWidth: 3, borderBottomColor: c.primary },
  tabText: { fontSize: 18, fontWeight: "700", color: c.muted },
  title: { fontSize: 27, fontWeight: "800", color: c.ink, letterSpacing: -0.6 },
  subtitle: { color: c.muted, fontSize: 15, lineHeight: 22, marginTop: -7 },
  grid: { flexDirection: "row", flexWrap: "wrap", gap: 12 },
  tile: {
    width: "48%",
    flexGrow: 1,
    minHeight: 185,
    borderRadius: 14,
    padding: 17,
    justifyContent: "space-between",
  },
  tileTitle: {
    color: "white",
    fontWeight: "800",
    fontSize: 22,
    letterSpacing: -0.4,
  },
  tileSub: { color: "white", fontSize: 12 },
  chip: {
    borderWidth: 1,
    borderColor: c.line,
    paddingHorizontal: 14,
    paddingVertical: 10,
    borderRadius: 25,
  },
});
