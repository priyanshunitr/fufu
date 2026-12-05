import { useCallback, useState } from "react";
import { Modal, ScrollView, StyleSheet, Text, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { Ionicons } from "@expo/vector-icons";
import { router, useFocusEffect } from "expo-router";
import {
  AppHeader,
  Button,
  IconButton,
  Notice,
  Loading,
} from "../../components/ui";
import { api, message, Page } from "../../lib/api";
import { useResource } from "../../lib/useResource";
import { DatingProfile } from "../../features/dating/types";
import { SwipeCard } from "../../features/dating/SwipeCard";
import { colors as c } from "../../theme";
export default function Discover() {
  const feed = useResource<Page<DatingProfile>>("/discovery");
  const refresh = feed.refresh;
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [match, setMatch] = useState<{ id: string; name: string } | null>(null);
  useFocusEffect(
    useCallback(() => {
      void refresh();
    }, [refresh]),
  );
  async function decide(person: DatingProfile, action: "like" | "pass") {
    setError("");
    try {
      const result = await api<{ match_id: string | null }>("/dating-actions", {
        method: "POST",
        body: { target_id: person.id, action },
      });
      if (result.match_id)
        setMatch({ id: result.match_id, name: person.display_name });
      await refresh();
    } catch (err) {
      setError(message(err));
      throw err;
    }
  }
  async function reconsider() {
    if (busy) return;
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
  const person = feed.data?.items[0];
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
        {!!(error || feed.error) && (
          <View style={{ padding: 16, gap: 8 }}>
            <Notice text={error || feed.error} error />
            <Button title="Try again" secondary onPress={refresh} />
          </View>
        )}
        {feed.loading ? (
          <View style={styles.empty}>
            <Loading />
          </View>
        ) : person ? (
          <SwipeCard
            key={person.id}
            profile={person}
            onDecide={(action) => decide(person, action)}
            onReconsider={reconsider}
          />
        ) : !feed.error ? (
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
        onRequestClose={() => setMatch(null)}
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
                setMatch(null);
                if (id) router.push("/chat/" + id);
              }}
            />
            <Button
              title="Keep swiping"
              variant="text"
              onPress={() => setMatch(null)}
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
