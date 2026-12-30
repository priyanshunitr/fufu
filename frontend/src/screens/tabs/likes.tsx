import { useState } from "react";
import {
  useWindowDimensions,
  Pressable,
  StyleSheet,
  Text,
  View,
} from "react-native";
import { Ionicons } from "@react-native-vector-icons/ionicons/static";
import { Introduction } from "../../features/chat/Introduction";
import { LikeProfile } from "../../features/dating/types";
import {
  AppHeader,
  EmptyState,
  IconButton,
  SectionTabs,
  Button,
  Loading,
  Notice,
  Screen,
} from "../../components/ui";
import { Image } from "../../platform/Image";
import { LinearGradient } from "../../platform/Gradient";
import { api, message, photoSource } from "../../lib/api";
import { usePaged } from "../../lib/usePaged";
import { router } from "../../navigation";
import { colors as c, type } from "../../theme";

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
      <SectionTabs
        labels={["Sent", "Received", "Matches"]}
        selected={filters.indexOf(filter)}
        select={(index) => setFilter(filters[index])}
      />
      <LikeList
        key={filter + revision}
        filter={filter}
        reset={() => setRevision((value) => value + 1)}
      />
    </Screen>
  );
}

function LikeList({ filter, reset }: { filter: Filter; reset: () => void }) {
  const { width, fontScale } = useWindowDimensions();
  const single = width < 360 || fontScale > 1.3;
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
      {filter === "sent" && list.items.some((p) => !p.conversation_id) && (
        <Text style={styles.hint}>
          Send one message. Chat freely after a reply or a like back.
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
        <EmptyState
          icon="heart-outline"
          title={
            filter === "matches"
              ? "No matches yet"
              : filter === "received"
                ? "No likes yet"
                : "No likes sent yet"
          }
          detail={empty[filter]}
        >
          <Button
            title="Discover people"
            onPress={() => router.navigate("/discover")}
          />
        </EmptyState>
      )}
      <View style={styles.grid}>
        {list.items.map((p) => (
          <View
            key={p.id}
            style={[styles.row, single && { width: "100%", maxWidth: 340 }]}
          >
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={"View " + p.display_name + "'s profile"}
              style={styles.person}
              onPress={() => router.push("/dating-profile/" + p.id)}
            >
              {p.photo_id ? (
                <Image
                  source={photoSource(p.photo_id)}
                  style={StyleSheet.absoluteFill}
                  contentFit="cover"
                  cachePolicy="none"
                />
              ) : (
                <Ionicons name="person" size={48} color="white" />
              )}
              <LinearGradient
                pointerEvents="none"
                colors={["transparent", "rgba(0,0,0,0.87)"]}
                style={styles.shade}
              />
              <Text numberOfLines={1} style={styles.name}>
                {p.display_name}{" "}
                <Text style={{ fontWeight: "400" }}>{p.age}</Text>
              </Text>
            </Pressable>
            <View
              style={[
                styles.actions,
                filter === "received" && p.conversation_id
                  ? { flexDirection: "column", alignItems: "stretch", gap: 6 }
                  : null,
              ]}
            >
              {p.conversation_id ? (
                <View
                  style={
                    filter === "received" && p.conversation_id
                      ? undefined
                      : { flex: 1 }
                  }
                >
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
                  <IconButton
                    icon="heart-dislike-outline"
                    label="Undo like"
                    disabled={busy}
                    onPress={() => void decide(p, "undo")}
                  />
                </>
              ) : (
                <IconButton
                  icon="close"
                  label="Pass"
                  disabled={busy}
                  onPress={() => void decide(p, "pass")}
                />
              )}
              {filter === "received" && (
                <View
                  style={
                    filter === "received" && p.conversation_id
                      ? undefined
                      : { flex: 1 }
                  }
                >
                  <Button
                    title="Like back"
                    variant="accent"
                    disabled={busy}
                    onPress={() => void decide(p, "like")}
                  />
                </View>
              )}
            </View>
          </View>
        ))}
      </View>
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
  grid: { flexDirection: "row", flexWrap: "wrap", columnGap: "4%", rowGap: 18 },
  hint: { ...type.body, color: c.muted },
  row: { width: "48%", maxWidth: 235, gap: 8 },
  person: {
    borderRadius: 16,
    aspectRatio: 0.83,
    overflow: "hidden",
    backgroundColor: c.muted,
    alignItems: "center",
    justifyContent: "center",
  },
  shade: { position: "absolute", bottom: 0, width: "100%", height: "46%" },
  name: {
    ...type.title,
    color: "white",
    position: "absolute",
    left: 12,
    bottom: 12,
    right: 10,
  },
  actions: { flexDirection: "row", alignItems: "center", gap: 2 },
});
