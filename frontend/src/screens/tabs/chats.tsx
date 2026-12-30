import { useState } from "react";
import {
  useWindowDimensions,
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
  EmptyState,
  AppHeader,
  Button,
  Notice,
  Loading,
} from "../../components/ui";
import { usePaged } from "../../lib/usePaged";
import { LikeProfile, Match } from "../../features/dating/types";
import { Introduction } from "../../features/chat/Introduction";
import { Avatar } from "../../features/dating/Avatar";
import { colors as c, type } from "../../theme";
export default function Chats() {
  const { width } = useWindowDimensions();
  const columns = width >= 720 && (width < 880 || width >= 955);
  const matches = usePaged<Match>("/matches");
  const sent = usePaged<LikeProfile>("/me/likes?filter=sent");
  const [recipient, setRecipient] = useState<LikeProfile | null>(null);
  const [search, setSearch] = useState("");
  const query = search.trim().toLowerCase();
  const named = (p: { display_name: string }) =>
    p.display_name.toLowerCase().includes(query);
  const items = matches.items.filter(named);
  const active = items.filter(
    (m) => m.status === "active" && m.mutual !== false,
  );
  // The two lists paginate independently. A sent like may already have a
  // conversation on a later page, or one may have just been created.
  const inChats = new Set(matches.items.map((m) => m.user_id));
  const pending = sent.items.filter(
    (p) => !p.conversation_id && !inChats.has(p.id) && named(p),
  );
  const loading = matches.loading || sent.loading;
  const empty =
    !loading &&
    !matches.error &&
    !sent.error &&
    !items.length &&
    !pending.length &&
    !sent.next &&
    !matches.next;
  function refresh() {
    void matches.refresh();
    void sent.refresh();
  }
  return (
    <Screen
      title="Chats"
      header={<AppHeader title="Chats" />}
      onRefresh={refresh}
      refreshing={loading}
    >
      <View style={styles.search}>
        <Ionicons name="search" color={c.muted} size={20} />
        <TextInput
          accessibilityLabel="Search likes and conversations"
          placeholder="Search by name"
          placeholderTextColor={c.muted}
          value={search}
          onChangeText={setSearch}
          style={styles.searchInput}
        />
      </View>
      <Notice text={matches.error} error />
      {sent.error !== matches.error && <Notice text={sent.error} error />}
      {!!(matches.error || sent.error) && (
        <Button title="Refresh Chats" secondary onPress={refresh} />
      )}
      {loading && <Loading />}
      {(!!pending.length || !!sent.next || !!active.length) && (
        <View
          style={[styles.stack, columns && { flexDirection: "row", gap: 26 }]}
        >
          {(!!pending.length || !!sent.next) && (
            <View style={columns ? styles.column : styles.stack}>
              <Text style={styles.heading}>People you liked</Text>
              <ScrollView
                horizontal
                showsHorizontalScrollIndicator={false}
                keyboardShouldPersistTaps="handled"
                contentContainerStyle={styles.liked}
              >
                {pending.map((p) => (
                  <View key={p.id} style={styles.like}>
                    <Pressable
                      accessibilityRole="button"
                      accessibilityLabel={
                        "View " + p.display_name + "'s profile"
                      }
                      onPress={() => router.push("/dating-profile/" + p.id)}
                      style={styles.profile}
                    >
                      <Avatar photoID={p.photo_id ?? undefined} size={68} />
                      <Text numberOfLines={1} style={styles.matchName}>
                        {p.display_name}
                      </Text>
                    </Pressable>
                    <Pressable
                      accessibilityRole="button"
                      accessibilityLabel={"Message " + p.display_name}
                      onPress={() => setRecipient(p)}
                      style={styles.message}
                    >
                      <Text style={styles.messageLabel}>Message</Text>
                    </Pressable>
                  </View>
                ))}
                {sent.next && (
                  <Button
                    title="More liked profiles"
                    secondary
                    busy={sent.busy}
                    onPress={sent.more}
                  />
                )}
              </ScrollView>
            </View>
          )}
          {!!active.length && (
            <View style={columns ? styles.column : styles.stack}>
              <Text style={styles.heading}>
                Matches{" "}
                <Text style={{ color: c.muted, fontSize: 14 }}>
                  {active.length}
                </Text>
              </Text>

              <ScrollView
                horizontal
                showsHorizontalScrollIndicator={false}
                contentContainerStyle={{ gap: 14, paddingVertical: 2 }}
              >
                {active.slice(0, 12).map((m) => (
                  <Pressable
                    key={m.id}
                    accessibilityRole="button"
                    accessibilityLabel={"Chat with " + m.display_name}
                    onPress={() => router.push("/chat/" + m.id)}
                    style={{ alignItems: "center", width: 76, gap: 6 }}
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
            </View>
          )}
        </View>
      )}
      {recipient && (
        <Introduction
          person={recipient}
          close={() => setRecipient(null)}
          sent={(id) => {
            setRecipient(null);
            refresh();
            router.push("/chat/" + id);
          }}
        />
      )}
      {!!items.length && (
        <Text style={[styles.heading, { marginTop: 6 }]}>Messages</Text>
      )}
      {empty && !query && (
        <EmptyState
          icon="chatbubbles-outline"
          title="Start a conversation"
          detail="Like a profile in Discover to send an introduction here. You can keep chatting when they reply or like you back."
        >
          <Button
            title="Discover people"
            variant="accent"
            onPress={() => router.navigate("/discover")}
          />
        </EmptyState>
      )}
      {empty && !!query && (
        <Text style={styles.emptyCopy}>
          No likes or conversations found for “{search}”.
        </Text>
      )}
      <View>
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
            <View style={{ flex: 1, gap: 4 }}>
              <Text numberOfLines={1} style={styles.name}>
                {m.display_name}
              </Text>
              <Text
                numberOfLines={1}
                style={{
                  color: m.unread ? c.ink : c.muted,
                  fontSize: 15,
                  lineHeight: 21,
                  fontWeight: m.unread ? "600" : "400",
                }}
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
                <Text style={{ color: c.ink, fontWeight: "800", fontSize: 13 }}>
                  {m.unread}
                </Text>
              </View>
            )}
          </Pressable>
        ))}
      </View>
      {matches.next && (
        <Button
          title="More conversations"
          secondary
          busy={matches.busy}
          onPress={matches.more}
        />
      )}
    </Screen>
  );
}
const styles = StyleSheet.create({
  stack: { gap: 12 },
  column: { flex: 1, minWidth: 0, gap: 12 },
  search: {
    flexDirection: "row",
    gap: 10,
    alignItems: "center",
    minHeight: 50,
    backgroundColor: c.surfaceContainer,
    borderRadius: 13,
    paddingHorizontal: 16,
  },
  searchInput: { flex: 1, fontSize: 16, paddingVertical: 5, color: c.ink },
  heading: { ...type.section, color: c.ink, marginTop: 6 },
  liked: { gap: 12, alignItems: "center" },
  like: { width: 90, gap: 5 },
  profile: { alignItems: "center", gap: 8 },
  message: {
    minHeight: 44,
    borderRadius: 11,
    backgroundColor: c.ink,
    alignItems: "center",
    justifyContent: "center",
  },
  messageLabel: {
    color: c.onPrimary,
    fontSize: 14,
    fontWeight: "700",
  },
  ring: {
    padding: 3,
    borderWidth: 2,
    borderColor: c.orange,
    borderRadius: 44,
  },
  matchName: { fontSize: 14, color: c.ink, fontWeight: "600" },
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: 15,
    paddingVertical: 13,
    borderBottomWidth: 1,
    borderBottomColor: c.line,
  },
  name: { ...type.section, color: c.ink },
  unread: {
    backgroundColor: c.orange,
    minWidth: 24,
    height: 24,
    borderRadius: 12,
    alignItems: "center",
    justifyContent: "center",
    paddingHorizontal: 5,
  },
  emptyCopy: {
    color: c.muted,
    fontSize: 15,
    lineHeight: 23,
    textAlign: "center",
  },
});
