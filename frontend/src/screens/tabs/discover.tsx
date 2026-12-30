import { useEffect, useState } from "react";
import {
  Platform,
  useWindowDimensions,
  Modal,
  ScrollView,
  StyleSheet,
  Text,
  View,
} from "react-native";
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
import { message } from "../../lib/api";
import { useDiscoveryQueue } from "../../features/dating/useDiscoveryQueue";
import { SwipeCard } from "../../features/dating/SwipeCard";
import { colors as c } from "../../theme";
export default function Discover() {
  const { width } = useWindowDimensions();
  const feed = useDiscoveryQueue();
  const refresh = feed.refresh;
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const busy = feed.reconsidering;
  const match = feed.matches[0];
  useEffect(() => {
    if (!notice) return;
    const timer = setTimeout(() => setNotice(""), 4000);
    return () => clearTimeout(timer);
  }, [notice]);
  async function reconsider() {
    setNotice("");
    setError("");
    try {
      const restored = await feed.reconsider();
      if (restored !== undefined)
        setNotice(
          restored
            ? "Passed profiles are eligible again."
            : feed.getSnapshot().hasMore
              ? "Passes reset. Scroll for more profiles."
              : "No additional profiles available right now.",
        );
    } catch (err) {
      setError(message(err));
    }
  }
  const person = feed.items[feed.index];
  return (
    <SafeAreaView style={styles.safe} edges={["top", "left", "right"]}>
      <View style={styles.frame}>
        <AppHeader
          title={Platform.OS === "web" && width >= 880 ? "Discover" : undefined}
          right={
            <View style={{ flexDirection: "row", alignItems: "center" }}>
              {person && (
                <Text
                  style={{
                    color: c.muted,
                    fontSize: 14,
                    fontWeight: "600",
                    marginRight: 6,
                  }}
                >
                  {feed.index + 1} of {feed.items.length}
                  {feed.hasMore ? "+" : ""}
                </Text>
              )}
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
        {!!(error || feed.error || feed.failed) && (
          <View
            style={{
              padding: 16,
              gap: 8,
              width: "100%",
              maxWidth: 520,
              alignSelf: "center",
              flex: person ? undefined : 1,
              justifyContent: "center",
            }}
          >
            <Notice
              text={
                feed.failed
                  ? "Some swipes couldn't be saved. Try again to save them."
                  : error || feed.error
              }
              error
            />
            <Button
              title="Try again"
              secondary
              onPress={
                feed.failed
                  ? feed.retry
                  : error
                    ? reconsider
                    : feed.hasMore
                      ? feed.retry
                      : refresh
              }
            />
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
            onBrowse={feed.browse}
            onDecide={feed.decide}
            previousProfile={feed.items[feed.index - 1]}
            nextProfile={feed.items[feed.index + 1]}
            imageSource={feed.photoSource}
            disabled={busy}
            reconsiderDisabled={feed.failed > 0}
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
            <View style={{ width: "100%", maxWidth: 320, gap: 8 }}>
              <Button
                title="Discovery settings"
                variant="accent"
                onPress={() => router.push("/dating-settings")}
              />
              <Button title="Check again" secondary onPress={refresh} />
              <Button
                title="Reconsider passed profiles"
                variant="text"
                busy={busy}
                disabled={feed.failed > 0}
                onPress={reconsider}
              />
            </View>
          </ScrollView>
        ) : null}
        {(busy || !!notice) && (
          <View pointerEvents="none" style={styles.status}>
            <Text accessibilityLiveRegion="polite" style={styles.statusText}>
              {busy
                ? feed.pending
                  ? "Saving your swipes…"
                  : "Checking passed profiles…"
                : notice}
            </Text>
          </View>
        )}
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
              variant="accent"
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
  frame: { flex: 1, width: "100%" },
  status: {
    position: "absolute",
    top: 88,
    left: 12,
    right: 76,
    alignItems: "flex-start",
  },
  statusText: {
    color: "white",
    backgroundColor: "rgba(33,26,29,0.92)",
    paddingHorizontal: 14,
    paddingVertical: 10,
    borderRadius: 14,
    overflow: "hidden",
    fontSize: 14,
  },
  empty: {
    flexGrow: 1,
    alignItems: "center",
    justifyContent: "center",
    padding: 24,
    width: "100%",
    maxWidth: 460,
    alignSelf: "center",
    gap: 16,
  },
  pulse: {
    width: 64,
    height: 64,
    borderRadius: 20,
    backgroundColor: c.orange,
    alignItems: "center",
    justifyContent: "center",
  },
  title: {
    fontSize: 28,
    letterSpacing: -0.9,
    lineHeight: 32,
    textAlign: "center",
    fontWeight: "700",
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
    backgroundColor: c.card,
    borderRadius: 20,
    padding: 28,
    gap: 24,
    alignSelf: "center",
    width: "100%",
    maxWidth: 400,
  },
  matchTitle: {
    fontSize: 28,
    fontWeight: "700",
    color: c.primary,
    letterSpacing: 0,
  },
});
