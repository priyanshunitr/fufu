import { useState } from "react";
import {
  Pressable,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  View,
} from "react-native";
import { Ionicons } from "@react-native-vector-icons/ionicons/static";
import { router } from "../../navigation";
import {
  Screen,
  AppHeader,
  Button,
  Notice,
  Loading,
} from "../../components/ui";
import { usePaged } from "../../lib/usePaged";
import { Match } from "../../features/dating/types";
import { Avatar } from "../../features/dating/Avatar";
import { colors as c } from "../../theme";
export default function Chats() {
  const matches = usePaged<Match>("/matches");
  const [search, setSearch] = useState("");
  const items = matches.items.filter((m) =>
    m.display_name.toLowerCase().includes(search.toLowerCase()),
  );
  const active = matches.items.filter(
    (m) => m.status === "active" && m.mutual !== false,
  );
  return (
    <Screen
      title="Chats"
      header={<AppHeader title="Chats" />}
      onRefresh={matches.refresh}
      refreshing={matches.loading}
    >
      <View style={styles.search}>
        <Ionicons name="search" color={c.muted} size={20} />
        <TextInput
          accessibilityLabel="Search matches"
          placeholder="Search your matches"
          placeholderTextColor={c.muted}
          value={search}
          onChangeText={setSearch}
          style={styles.searchInput}
        />
      </View>
      <Notice text={matches.error} error />
      {matches.loading && <Loading />}
      <Text style={styles.heading}>
        New matches{" "}
        <Text style={{ color: c.muted, fontSize: 14 }}>{active.length}</Text>
      </Text>
      {!!active.length && (
        <ScrollView
          horizontal
          showsHorizontalScrollIndicator={false}
          contentContainerStyle={{ gap: 20, paddingVertical: 6 }}
        >
          {active.slice(0, 12).map((m) => (
            <Pressable
              key={m.id}
              accessibilityRole="button"
              accessibilityLabel={"Chat with " + m.display_name}
              onPress={() => router.push("/chat/" + m.id)}
              style={{ alignItems: "center", width: 82, gap: 9 }}
            >
              <View style={styles.ring}>
                <Avatar userID={m.user_id} size={56} />
              </View>
              <Text numberOfLines={1} style={styles.matchName}>
                {m.display_name}
              </Text>
            </Pressable>
          ))}
        </ScrollView>
      )}
      <Text style={[styles.heading, { marginTop: 12 }]}>Messages</Text>
      {!matches.loading && !matches.items.length && (
        <View style={styles.empty}>
          <Ionicons name="chatbubbles-outline" size={36} color={c.primary} />
          <Text style={styles.emptyTitle}>Start with a match</Text>
          <Text style={styles.emptyCopy}>
            When you both like each other, your conversation starts here.
          </Text>
          <Button
            title="Discover people"
            onPress={() => router.navigate("/discover")}
          />
        </View>
      )}
      {!matches.loading && !!matches.items.length && !items.length && (
        <Text style={styles.emptyCopy}>No matches found for “{search}”.</Text>
      )}
      {items.map((m) => (
        <Pressable
          key={m.id}
          accessibilityRole="button"
          accessibilityLabel={
            "Open conversation with " +
            m.display_name +
            (m.unread ? ", " + m.unread + " unread" : "")
          }
          onPress={() => router.push("/chat/" + m.id)}
          style={({ pressed }) => [styles.row, pressed && { opacity: 0.6 }]}
        >
          <Avatar
            userID={m.status === "active" ? m.user_id : undefined}
            size={56}
          />
          <View style={{ flex: 1, gap: 7 }}>
            <Text numberOfLines={1} style={styles.name}>
              {m.display_name}
            </Text>
            <Text
              numberOfLines={1}
              style={{ color: m.unread ? c.ink : c.muted, fontSize: 14 }}
            >
              {m.status !== "active"
                ? "Connection ended"
                : m.phase === "waiting"
                  ? "Waiting for a reply or a like back"
                  : m.phase === "reply"
                    ? "Introduction · " + m.last_message
                    : m.last_message || "You matched. Make the first move."}
            </Text>
          </View>
          {!!m.unread && (
            <View style={styles.unread}>
              <Text style={{ color: "white", fontWeight: "700", fontSize: 11 }}>
                {m.unread}
              </Text>
            </View>
          )}
        </Pressable>
      ))}
      {matches.next && (
        <Button
          title="More matches"
          secondary
          busy={matches.busy}
          onPress={matches.more}
        />
      )}
    </Screen>
  );
}
const styles = StyleSheet.create({
  search: {
    flexDirection: "row",
    gap: 10,
    alignItems: "center",
    minHeight: 56,
    backgroundColor: c.surfaceContainer,
    borderRadius: 28,
    paddingHorizontal: 16,
  },
  searchInput: { flex: 1, fontSize: 16, paddingVertical: 5, color: c.ink },
  heading: { fontSize: 16, fontWeight: "500", color: c.ink },
  ring: {
    padding: 3,
    borderWidth: 0,
    borderRadius: 44,
  },
  matchName: { fontSize: 13, color: c.ink, fontWeight: "600" },
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: 15,
    paddingVertical: 15,
    borderBottomWidth: 1,
    borderBottomColor: c.line,
  },
  name: { fontSize: 16, fontWeight: "500", color: c.ink },
  unread: {
    backgroundColor: c.primary,
    minWidth: 20,
    height: 20,
    borderRadius: 10,
    alignItems: "center",
    justifyContent: "center",
    paddingHorizontal: 5,
  },
  empty: { alignItems: "center", gap: 20, paddingVertical: 36 },
  emptyTitle: { fontSize: 22, fontWeight: "400", color: c.ink },
  emptyCopy: {
    color: c.muted,
    fontSize: 15,
    lineHeight: 23,
    textAlign: "center",
  },
});
