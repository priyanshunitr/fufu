import { useState } from "react";
import { Pressable, StyleSheet, Text, View } from "react-native";
import { Ionicons } from "@react-native-vector-icons/ionicons/static";
import { Introduction } from "../../features/chat/Introduction";
import { LikeProfile } from "../../features/dating/types";
import {
  AppHeader,
  Button,
  Loading,
  Notice,
  Screen,
} from "../../components/ui";
import { Avatar } from "../../features/dating/Avatar";
import { api, message } from "../../lib/api";
import { usePaged } from "../../lib/usePaged";
import { router } from "../../navigation";
import { colors as c } from "../../theme";

const filters = ["sent", "received", "matches"] as const;
type Filter = (typeof filters)[number];
const empty = {
  sent: "People you like in Discover will appear here.",
  received: "When someone likes you, you’ll see their profile here.",
  matches: "When you both like each other, your match will appear here.",
};

export default function Likes() {
  const [filter, setFilter] = useState<Filter>("sent");
  const [revision, setRevision] = useState(0);
  return (
    <Screen title="Likes" header={<AppHeader title="Likes" />}>
      <View accessibilityRole="tablist" style={styles.tabs}>
        {filters.map((tab) => (
          <Pressable
            key={tab}
            accessibilityRole="tab"
            accessibilityState={{ selected: filter === tab }}
            onPress={() => setFilter(tab)}
            style={[styles.tab, filter === tab && styles.selected]}
          >
            <Text
              style={[styles.label, filter === tab && { color: c.primary }]}
            >
              {tab[0].toUpperCase() + tab.slice(1)}
            </Text>
          </Pressable>
        ))}
      </View>
      <LikeList
        key={filter + revision}
        filter={filter}
        reset={() => setRevision((value) => value + 1)}
      />
    </Screen>
  );
}

function LikeList({ filter, reset }: { filter: Filter; reset: () => void }) {
  const list = usePaged<LikeProfile>("/me/likes?filter=" + filter);
  const [recipient, setRecipient] = useState<LikeProfile | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  async function decide(person: LikeProfile, action: "like" | "pass" | "undo") {
    if (busy) return;
    setBusy(true);
    setError("");
    try {
      if (action === "undo") {
        await api("/me/likes/" + person.id, { method: "DELETE" });
      } else {
        const result = await api<{ match_id: string | null }>(
          "/dating-actions",
          { method: "POST", body: { target_id: person.id, action } },
        );
        if (result.match_id) router.push("/chat/" + result.match_id);
      }
      reset();
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  const problem = error || list.error;
  return (
    <>
      {filter === "sent" && list.items.length > 0 && (
        <Text style={styles.hint}>
          Send one introduction. You can keep chatting as soon as they reply or
          like you back.
        </Text>
      )}
      {problem && (
        <View>
          <Notice text={problem} error />
          <Button
            title="Refresh likes"
            variant="text"
            onPress={() => {
              reset();
            }}
          />
        </View>
      )}
      {list.loading && <Loading />}
      {!list.loading && !problem && !list.items.length && (
        <View style={styles.empty}>
          <Ionicons name="heart-outline" size={38} color={c.primary} />
          <Text style={[styles.hint, { textAlign: "center" }]}>
            {empty[filter]}
          </Text>
          <Button
            title="Discover people"
            secondary
            onPress={() => router.navigate("/discover")}
          />
        </View>
      )}
      {list.items.map((p) => (
        <View key={p.id} style={styles.row}>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={"View " + p.display_name + "'s profile"}
            style={styles.person}
            onPress={() => router.push("/dating-profile/" + p.id)}
          >
            <Avatar photoID={p.photo_id ?? undefined} size={58} />
            <Text numberOfLines={1} style={styles.name}>
              {p.display_name}{" "}
              <Text style={{ fontWeight: "400" }}>{p.age}</Text>
            </Text>
            <Ionicons name="chevron-forward" color={c.muted} size={20} />
          </Pressable>
          <View style={styles.actions}>
            {p.conversation_id ? (
              <View style={{ flex: 1 }}>
                <Button
                  title="Open chat"
                  secondary={filter === "received"}
                  onPress={() => router.push("/chat/" + p.conversation_id)}
                />
              </View>
            ) : filter === "sent" ? (
              <>
                <View style={{ flex: 1 }}>
                  <Button
                    title="Message"
                    disabled={busy}
                    onPress={() => setRecipient(p)}
                  />
                </View>
                <Button
                  title="Undo like"
                  variant="text"
                  disabled={busy}
                  onPress={() => void decide(p, "undo")}
                />
              </>
            ) : (
              <Button
                title="Pass"
                secondary
                disabled={busy}
                onPress={() => void decide(p, "pass")}
              />
            )}
            {filter === "received" && (
              <View style={{ flex: 1 }}>
                <Button
                  title="Like back"
                  disabled={busy}
                  onPress={() => void decide(p, "like")}
                />
              </View>
            )}
          </View>
        </View>
      ))}
      {list.next && (
        <Button
          title="Show more"
          secondary
          busy={list.busy}
          onPress={list.more}
        />
      )}
      {recipient && (
        <Introduction
          person={recipient}
          close={() => setRecipient(null)}
          sent={(id) => {
            setRecipient(null);
            reset();
            router.push("/chat/" + id);
          }}
        />
      )}
    </>
  );
}

const styles = StyleSheet.create({
  tabs: { flexDirection: "row", borderBottomWidth: 1, borderColor: c.line },
  tab: {
    flex: 1,
    alignItems: "center",
    justifyContent: "center",
    minHeight: 48,
    borderBottomWidth: 3,
    borderColor: "transparent",
  },
  selected: { borderColor: c.primary },
  label: { fontSize: 15, fontWeight: "600", color: c.muted },
  hint: { fontSize: 15, lineHeight: 22, color: c.muted },
  empty: { padding: 32, gap: 18, alignItems: "center" },
  row: {
    gap: 12,
    borderBottomWidth: StyleSheet.hairlineWidth,
    borderColor: c.line,
    paddingBottom: 18,
  },
  person: { flexDirection: "row", alignItems: "center", gap: 12 },
  name: { flex: 1, fontSize: 19, fontWeight: "600", color: c.ink },
  actions: { flexDirection: "row", gap: 10, alignItems: "center" },
});
