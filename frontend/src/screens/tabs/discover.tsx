import { useState } from "react";
import { Modal, ScrollView, StyleSheet, Text, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { Ionicons } from "@react-native-vector-icons/ionicons/static";
import { router } from "../../navigation";
import {
  AppHeader,
  Button,
  IconButton,
  Notice,
  Loading,
} from "../../components/ui";
import { api, message } from "../../lib/api";
import { useDiscoveryQueue } from "../../features/dating/useDiscoveryQueue";
import { SwipeCard } from "../../features/dating/SwipeCard";
import { colors as c } from "../../theme";
export default function Discover() {
  const feed = useDiscoveryQueue();
  const refresh = feed.refresh;
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const match = feed.matches[0];
  async function reconsider() {
    if (busy || feed.pending || feed.failed) return;
    setBusy(true);
    setError("");
    try {
      await api("/me/passes", { method: "DELETE" });
      await refresh();
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  const person = feed.items[0];
  return (
    <SafeAreaView style={styles.safe} edges={["top", "left", "right"]}>
      <View style={styles.frame}>
        <AppHeader
          title="Discover"
          right={
            <View style={{ flexDirection: "row" }}>
              <IconButton
                icon="notifications-outline"
                label="Notifications"
                onPress={() => router.push("/notifications")}
              />
              <IconButton
                icon="options-outline"
                label="Discovery settings"
                onPress={() => router.push("/dating-settings")}
              />
            </View>
          }
        />
        {!!(
          error ||
          feed.error ||
          (feed.failed ? "A swipe could not be saved. Retry to continue." : "")
        ) && (
          <View style={{ padding: 16, gap: 8 }}>
            <Notice
              text={
                error ||
                feed.error ||
                (feed.failed
                  ? "A swipe could not be saved. Retry to continue."
                  : "")
              }
              error
            />
            <Button title="Try again" secondary onPress={feed.retry} />
          </View>
        )}
        {feed.loading || (!person && feed.pending > 0) ? (
          <View style={styles.empty}>
            <Loading />
          </View>
        ) : person ? (
          <SwipeCard
            key={person.id + ":" + person.photos.join(",")}
            profile={person}
            onDecide={async (action) => {
              if (!feed.decide(person, action)) throw new Error("Swipe paused");
            }}
            nextProfile={feed.items[1]}
            imageSource={feed.photoSource}
            disabled={feed.failed > 0 || busy}
            reconsiderDisabled={feed.pending > 0 || feed.failed > 0}
            onReconsider={reconsider}
          />
        ) : !feed.error && !feed.failed ? (
          <ScrollView contentContainerStyle={styles.empty}>
            <View style={styles.pulse}>
              <Ionicons name="people-outline" size={32} color={c.primary} />
            </View>
            <Text style={styles.title}>You’re all caught up</Text>
            <Text style={styles.copy}>
              Try a wider age range or check back later for more people. You can
              also revisit profiles you passed.
            </Text>
            <View style={{ width: "100%", maxWidth: 320, gap: 4 }}>
              <Button
                title="Discovery settings"
                onPress={() => router.push("/dating-settings")}
              />
              <Button title="Check again" variant="text" onPress={refresh} />
              <Button
                title="Reconsider passed profiles"
                variant="text"
                busy={busy}
                disabled={feed.pending > 0 || feed.failed > 0}
                onPress={reconsider}
              />
            </View>
          </ScrollView>
        ) : null}
      </View>
      <Modal
        visible={!!match}
        transparent
        animationType="fade"
        onRequestClose={() => feed.dismissMatch()}
      >
        <View style={styles.modal}>
          <View style={styles.matchCard}>
            <Ionicons name="heart" color={c.primary} size={32} />
            <Text style={styles.matchTitle}>It’s a match!</Text>
            <Text style={styles.copy}>
              You and {match?.name} liked each other.
            </Text>
            <Button
              title="Send a message"
              onPress={() => {
                const id = match?.id;
                feed.dismissMatch();
                if (id) router.push("/chat/" + id);
              }}
            />
            <Button
              title="Keep swiping"
              variant="text"
              onPress={() => feed.dismissMatch()}
            />
          </View>
        </View>
      </Modal>
    </SafeAreaView>
  );
}
const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: c.background },
  frame: { flex: 1, width: "100%", maxWidth: 520, alignSelf: "center" },
  empty: {
    flexGrow: 1,
    alignItems: "center",
    justifyContent: "center",
    padding: 24,
    gap: 16,
  },
  pulse: {
    width: 64,
    height: 64,
    borderRadius: 20,
    backgroundColor: c.sage,
    alignItems: "center",
    justifyContent: "center",
  },
  title: {
    fontSize: 24,
    lineHeight: 32,
    textAlign: "center",
    fontWeight: "400",
    color: c.ink,
  },
  copy: { fontSize: 16, lineHeight: 24, textAlign: "center", color: c.muted },
  modal: {
    flex: 1,
    backgroundColor: "rgba(22,25,33,0.75)",
    justifyContent: "center",
    padding: 28,
  },
  matchCard: {
    backgroundColor: c.surfaceContainer,
    borderRadius: 28,
    padding: 28,
    gap: 24,
    alignSelf: "center",
    width: "100%",
    maxWidth: 400,
  },
  matchTitle: {
    fontSize: 28,
    fontWeight: "400",
    color: c.primary,
    letterSpacing: 0,
  },
});
