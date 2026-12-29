import { useState } from "react";
import {
  KeyboardAvoidingView,
  Modal,
  Platform,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  View,
} from "react-native";
import { v4 as randomUUID } from "uuid";
import { Button, IconButton, Notice } from "../../components/ui";
import { Avatar } from "../dating/Avatar";
import { LikeProfile } from "../dating/types";
import { api, message } from "../../lib/api";
import { colors as c } from "../../theme";

export function Introduction({
  person,
  close,
  sent,
}: {
  person: Pick<LikeProfile, "id" | "display_name" | "photo_id">;
  close: () => void;
  sent: (id: string) => void;
}) {
  const [body, setBody] = useState("");
  const [clientID, setClientID] = useState(() => randomUUID());
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  async function send() {
    if (busy || !body.trim()) return;
    setBusy(true);
    setError("");
    try {
      const result = await api<{ match_id: string }>(
        "/me/likes/" + person.id + "/message",
        {
          method: "POST",
          body: { body: body.trim(), client_id: clientID },
        },
      );
      sent(result.match_id);
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <Modal
      transparent
      animationType="fade"
      onRequestClose={() => {
        if (!busy) close();
      }}
    >
      <KeyboardAvoidingView
        behavior={Platform.OS === "ios" ? "padding" : "height"}
        style={styles.overlay}
      >
        <ScrollView
          keyboardShouldPersistTaps="handled"
          contentContainerStyle={styles.dialogWrap}
        >
          <View style={styles.dialog}>
            <View style={styles.person}>
              <Avatar photoID={person.photo_id ?? undefined} size={42} />
              <Text numberOfLines={1} style={styles.name}>
                Message {person.display_name}
              </Text>
              <IconButton
                icon="close"
                label="Cancel introduction"
                disabled={busy}
                onPress={close}
              />
            </View>
            <Text style={styles.hint}>
              You can send one message now. Send more once they reply or like
              you back.
            </Text>
            <TextInput
              accessibilityLabel="Introduction"
              autoFocus
              multiline
              maxLength={2000}
              placeholder="Say hello…"
              placeholderTextColor={c.muted}
              style={styles.input}
              editable={!busy}
              value={body}
              onChangeText={(value) => {
                setBody(value);
                setClientID(randomUUID());
              }}
            />
            <Notice text={error} error />
            <Button
              title="Send introduction"
              busy={busy}
              disabled={!body.trim()}
              onPress={send}
            />
          </View>
        </ScrollView>
      </KeyboardAvoidingView>
    </Modal>
  );
}

const styles = StyleSheet.create({
  hint: { fontSize: 15, lineHeight: 22, color: c.muted },
  person: { flexDirection: "row", alignItems: "center", gap: 12 },
  name: { flex: 1, fontSize: 19, fontWeight: "600", color: c.ink },
  overlay: { flex: 1, backgroundColor: "rgba(22,18,21,0.55)" },
  dialogWrap: {
    flexGrow: 1,
    justifyContent: "center",
    alignItems: "center",
    padding: 16,
  },
  dialog: {
    width: "100%",
    maxWidth: 430,
    borderRadius: 24,
    padding: 20,
    gap: 16,
    backgroundColor: c.background,
  },
  input: {
    minHeight: 110,
    maxHeight: 200,
    textAlignVertical: "top",
    fontSize: 16,
    borderWidth: 1,
    borderColor: c.outline,
    borderRadius: 12,
    padding: 14,
    color: c.ink,
  },
});
