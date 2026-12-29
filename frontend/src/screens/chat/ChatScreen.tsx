import { useState } from "react";
import {
  FlatList,
  KeyboardAvoidingView,
  Modal,
  Platform,
  Pressable,
  StyleSheet,
  Text,
  TextInput,
  View,
} from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { router, useLocalSearchParams } from "../../navigation";
import { v4 as randomUUID } from "uuid";
import { Ionicons } from "@react-native-vector-icons/ionicons/static";
import {
  Button,
  IconButton,
  MenuRow,
  Notice,
  Loading,
} from "../../components/ui";
import { api, message } from "../../lib/api";
import { useChat } from "../../features/chat/useChat";
import { Avatar } from "../../features/dating/Avatar";
import { colors as c } from "../../theme";
export default function Chat() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const chat = useChat(id);
  const [body, setBody] = useState("");
  const [clientID, setClientID] = useState(() => randomUUID());
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(false);
  const [error, setError] = useState("");
  const [menu, setMenu] = useState(false);
  const [ending, setEnding] = useState(false);
  async function send() {
    if (busy || !body.trim()) return;
    setBusy(true);
    setFailed(false);
    setError("");
    try {
      await api("/matches/" + id + "/messages", {
        method: "POST",
        body: { body, client_id: clientID },
      });
      setBody("");
      setClientID(randomUUID());
      await chat.refresh();
    } catch (err) {
      setFailed(true);
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  async function unmatch() {
    setBusy(true);
    setError("");
    try {
      await api("/matches/" + id, { method: "DELETE" });
      setEnding(false);
      setMenu(false);
      await chat.refresh();
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  async function hide() {
    try {
      await api("/matches/" + id + "/inbox", { method: "DELETE" });
      router.replace("/chats");
    } catch (err) {
      setError(message(err));
    }
  }
  const report = (messageID?: string) => {
    if (!chat.match) return;
    setMenu(false);
    router.push({
      pathname: "/report",
      params: {
        user_id: chat.match.user_id,
        ...(messageID ? { message_id: messageID } : {}),
      },
    });
  };
  return (
    <SafeAreaView style={styles.safe}>
      <KeyboardAvoidingView
        behavior={Platform.OS === "ios" ? "padding" : "height"}
        style={styles.frame}
      >
        <View style={styles.header}>
          <IconButton
            icon="chevron-back"
            label="Back"
            color={c.primary}
            onPress={() =>
              router.canGoBack() ? router.back() : router.replace("/chats")
            }
          />
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="View profile"
            disabled={chat.match?.status !== "active"}
            onPress={() =>
              router.push("/dating-profile/" + chat.match!.user_id)
            }
            style={styles.person}
          >
            <Avatar
              userID={
                chat.match?.status === "active" ? chat.match.user_id : undefined
              }
              size={36}
            />
            <Text numberOfLines={1} style={styles.name}>
              {chat.match?.display_name ?? "Conversation"}
            </Text>
          </Pressable>
          <IconButton
            icon="ellipsis-horizontal"
            label="Conversation options"
            onPress={() => setMenu(true)}
          />
        </View>
        {!!(error || chat.error) && (
          <View style={{ padding: 14, gap: 8 }}>
            <Notice text={error || chat.error} error />
            <Button
              title="Refresh conversation"
              secondary
              onPress={chat.refresh}
            />
          </View>
        )}
        {chat.loading && <Loading />}
        <FlatList
          inverted
          data={chat.items}
          keyExtractor={(m) => m.id}
          keyboardShouldPersistTaps="handled"
          contentContainerStyle={styles.messages}
          ListFooterComponent={
            <View style={styles.history}>
              <Text style={styles.matchDate}>
                {chat.match
                  ? (chat.match.mutual === false
                      ? "Conversation started on "
                      : "You matched on ") +
                    new Date(chat.match.created_at).toLocaleDateString(
                      undefined,
                      { month: "long", day: "numeric" },
                    )
                  : ""}
              </Text>
              {chat.next && (
                <Button
                  title="Load older messages"
                  secondary
                  busy={chat.busy}
                  onPress={chat.more}
                />
              )}
              {!chat.items.length && chat.match?.status === "active" && (
                <Text style={styles.matchDate}>
                  You matched! Send a message to start chatting.
                </Text>
              )}
            </View>
          }
          renderItem={({ item: m }) => (
            <View
              style={[styles.messageRow, m.mine && { alignItems: "flex-end" }]}
            >
              <Pressable
                accessibilityRole={!m.mine ? "button" : undefined}
                accessibilityLabel={
                  m.body + (!m.mine ? ". Long press to report message." : "")
                }
                onLongPress={!m.mine ? () => report(m.id) : undefined}
                style={[styles.bubble, m.mine ? styles.mine : styles.theirs]}
              >
                <Text style={[styles.message, m.mine && { color: "white" }]}>
                  {m.body}
                </Text>
              </Pressable>
              <Text style={styles.time}>
                {new Date(m.created_at).toLocaleTimeString([], {
                  hour: "2-digit",
                  minute: "2-digit",
                })}
                {m.mine ? (m.read ? " · Read" : " · Sent") : ""}
              </Text>
            </View>
          )}
        />
        {chat.match?.phase === "waiting" ? (
          <View style={styles.composerWrap}>
            <Text accessibilityLiveRegion="polite" style={styles.matchDate}>
              Introduction sent. You can send more once they reply or like you
              back.
            </Text>
          </View>
        ) : chat.match?.status === "active" ? (
          <View style={styles.composerWrap}>
            {chat.match.phase === "reply" && (
              <Text style={styles.matchDate}>
                Reply or like them back to open this chat for both of you.
              </Text>
            )}
            {failed && (
              <Notice text="Message not confirmed. Tap send to retry." error />
            )}
            <View style={styles.composer}>
              <TextInput
                accessibilityLabel="Message"
                placeholder="Type a message…"
                placeholderTextColor={c.muted}
                value={body}
                onChangeText={(value) => {
                  setBody(value);
                  setClientID(randomUUID());
                  setFailed(false);
                }}
                editable={!busy}
                multiline
                maxLength={2000}
                style={styles.input}
              />
              <Pressable
                accessibilityRole="button"
                accessibilityLabel={failed ? "Retry message" : "Send message"}
                accessibilityState={{ disabled: busy || !body.trim() }}
                disabled={busy || !body.trim()}
                onPress={send}
                style={[
                  styles.send,
                  (busy || !body.trim()) && { opacity: 0.35 },
                ]}
              >
                <Ionicons name="arrow-up" size={23} color="white" />
              </Pressable>
            </View>
          </View>
        ) : (
          chat.match && (
            <View style={{ padding: 20, gap: 12 }}>
              <Text style={styles.matchDate}>This conversation has ended.</Text>
              <Button
                title="Remove conversation from inbox"
                secondary
                onPress={hide}
              />
            </View>
          )
        )}
      </KeyboardAvoidingView>
      <Modal
        visible={menu}
        transparent
        animationType="fade"
        onRequestClose={() => {
          setMenu(false);
          setEnding(false);
        }}
      >
        <View style={styles.modal}>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Close conversation options"
            onPress={() => {
              setMenu(false);
              setEnding(false);
            }}
            style={StyleSheet.absoluteFill}
          />
          <View style={styles.sheet}>
            <Text style={styles.sheetTitle}>Conversation options</Text>
            <Notice text={error} error />
            {chat.match?.status === "active" && (
              <MenuRow
                icon="person-outline"
                title="View profile"
                onPress={() => {
                  setMenu(false);
                  router.push("/dating-profile/" + chat.match!.user_id);
                }}
              />
            )}
            <MenuRow
              icon="flag-outline"
              title="Report or block person"
              onPress={() => report()}
            />
            {chat.match?.status === "active" && (
              <MenuRow
                icon="heart-dislike-outline"
                title={
                  chat.match.mutual === false ? "End conversation" : "Unmatch"
                }
                danger
                onPress={() => setEnding(true)}
              />
            )}
            {ending && (
              <View style={{ padding: 16, gap: 12 }}>
                <Text style={styles.matchDate}>
                  This ends messaging for both people. This connection cannot be
                  restored.
                </Text>
                <Button
                  title={
                    chat.match?.mutual === false
                      ? "End conversation for both"
                      : "Confirm unmatch"
                  }
                  busy={busy}
                  onPress={unmatch}
                />
                <Button
                  title="Keep connection"
                  secondary
                  onPress={() => setEnding(false)}
                />
              </View>
            )}
            <Button
              title="Close"
              secondary
              onPress={() => {
                setMenu(false);
                setEnding(false);
              }}
            />
          </View>
        </View>
      </Modal>
    </SafeAreaView>
  );
}
const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: c.background },
  frame: { flex: 1, width: "100%", maxWidth: 640, alignSelf: "center" },
  header: {
    flexDirection: "row",
    alignItems: "center",
    paddingHorizontal: 8,
    minHeight: 64,
    borderBottomColor: c.line,
    borderBottomWidth: 1,
  },
  person: {
    flex: 1,
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "flex-start",
    gap: 12,
  },
  name: { fontSize: 20, fontWeight: "400", color: c.ink, maxWidth: "75%" },
  messages: { paddingHorizontal: 18, paddingVertical: 18, flexGrow: 1 },
  history: { padding: 18, gap: 20 },
  matchDate: {
    color: c.muted,
    textAlign: "center",
    fontSize: 13,
    lineHeight: 21,
  },
  messageRow: { alignItems: "flex-start", marginBottom: 16, gap: 5 },
  bubble: {
    maxWidth: "84%",
    paddingHorizontal: 17,
    paddingVertical: 12,
    borderRadius: 23,
  },
  mine: { backgroundColor: c.primary, borderBottomRightRadius: 5 },
  theirs: { backgroundColor: c.soft, borderBottomLeftRadius: 5 },
  message: { fontSize: 16, lineHeight: 23, color: c.ink },
  time: { fontSize: 12, color: c.muted, paddingHorizontal: 5 },
  composerWrap: {
    padding: 12,
    borderTopWidth: 1,
    borderTopColor: c.line,
    gap: 6,
  },
  composer: {
    flexDirection: "row",
    alignItems: "flex-end",
    borderWidth: 1,
    borderColor: c.outline,
    borderRadius: 26,
    padding: 6,
    gap: 8,
  },
  input: {
    flex: 1,
    fontSize: 16,
    minHeight: 48,
    maxHeight: 120,
    paddingHorizontal: 12,
    paddingVertical: 9,
    color: c.ink,
  },
  send: {
    width: 48,
    height: 48,
    borderRadius: 24,
    backgroundColor: c.primary,
    alignItems: "center",
    justifyContent: "center",
  },
  modal: {
    flex: 1,
    backgroundColor: "rgba(0,0,0,0.4)",
    justifyContent: "flex-end",
  },
  sheet: {
    padding: 22,
    paddingBottom: 35,
    backgroundColor: c.background,
    borderTopLeftRadius: 24,
    borderTopRightRadius: 24,
    gap: 10,
  },
  sheetTitle: { fontSize: 22, fontWeight: "400", color: c.ink, padding: 12 },
});
