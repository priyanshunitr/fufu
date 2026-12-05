import { useCallback, useState } from "react";
import { Modal, StyleSheet, Text, View } from "react-native";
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
        ) : (
          <View style={styles.empty}>
            <View style={styles.pulse}>
              <Ionicons name="flame" size={55} color={c.primary} />
            </View>
            <Text style={styles.title}>Your next spark is out there</Text>
            <Text style={styles.copy}>
              Set up your dating profile or adjust your preferences to discover
              more people.
            </Text>
            <View style={{ width: "100%", gap: 12 }}>
              <Button
                title="Discovery settings"
                onPress={() => router.push("/dating-settings")}
              />
              <Button title="Check again" secondary onPress={refresh} />
              <Button
                title="Reconsider passed profiles"
                secondary
                busy={busy}
                onPress={reconsider}
              />
            </View>
          </View>
        )}
      </View>
      <Modal
        visible={!!match}
        transparent
        animationType="fade"
        onRequestClose={() => setMatch(null)}
      >
        <View style={styles.modal}>
          <View style={styles.matchCard}>
            <Ionicons name="heart" color={c.primary} size={72} />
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
              secondary
              onPress={() => setMatch(null)}
            />
          </View>
        </View>
      </Modal>
    </SafeAreaView>
  );
}
const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: "white" },
  frame: { flex: 1, width: "100%", maxWidth: 520, alignSelf: "center" },
  empty: {
    flex: 1,
    alignItems: "center",
    justifyContent: "center",
    padding: 32,
    gap: 22,
  },
  pulse: {
    width: 130,
    height: 130,
    borderRadius: 65,
    backgroundColor: c.sage,
    alignItems: "center",
    justifyContent: "center",
    borderWidth: 12,
    borderColor: "#FFF5F8",
  },
  title: { fontSize: 23, textAlign: "center", fontWeight: "700", color: c.ink },
  copy: { fontSize: 15, lineHeight: 23, textAlign: "center", color: c.muted },
  modal: {
    flex: 1,
    backgroundColor: "rgba(22,25,33,0.75)",
    justifyContent: "center",
    padding: 28,
  },
  matchCard: {
    backgroundColor: "white",
    borderRadius: 28,
    padding: 28,
    gap: 24,
    alignSelf: "center",
    width: "100%",
    maxWidth: 400,
  },
  matchTitle: {
    fontSize: 38,
    fontWeight: "900",
    color: c.primary,
    letterSpacing: -1.5,
  },
});
