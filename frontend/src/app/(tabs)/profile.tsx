import { useCallback, useState } from "react";
import { router, useFocusEffect } from "expo-router";
import { Pressable, StyleSheet, Text, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import {
  Screen,
  AppHeader,
  Card,
  Button,
  Field,
  Notice,
  MenuRow,
  s,
} from "../../components/ui";
import { useAuth } from "../../features/auth/AuthProvider";
import { Avatar } from "../../features/dating/Avatar";
import { api, message, Page } from "../../lib/api";
import { useResource } from "../../lib/useResource";
import { colors as c } from "../../theme";
export default function Profile() {
  const { user, refresh, signOut } = useAuth();
  const catalog = useResource<Page<{ id: string; name: string }>>("/interests");
  const photos = useResource<Page<{ id: string }>>("/me/photos");
  const photoRefresh = photos.refresh;
  useFocusEffect(
    useCallback(() => {
      void photoRefresh();
    }, [photoRefresh]),
  );
  const [editing, setEditing] = useState(false);
  const [name, setName] = useState(user?.display_name ?? "");
  const [bio, setBio] = useState(user?.bio ?? "");
  const [interests, setInterests] = useState(user?.interests ?? []);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  async function save() {
    setBusy(true);
    setError("");
    setNotice("");
    try {
      await api("/me/community-profile", {
        method: "PATCH",
        body: { display_name: name, bio, interests },
      });
      await refresh();
      setNotice("Profile updated.");
      setEditing(false);
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  async function logout() {
    if (busy) return;
    setBusy(true);
    setError("");
    try {
      await signOut();
      router.replace("/sign-in");
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  const age = user?.birth_date
    ? (() => {
        const date = new Date(user.birth_date),
          now = new Date();
        return (
          now.getFullYear() -
          date.getFullYear() -
          (now.getMonth() < date.getMonth() ||
          (now.getMonth() === date.getMonth() && now.getDate() < date.getDate())
            ? 1
            : 0)
        );
      })()
    : null;
  return (
    <Screen title="Profile" header={<AppHeader />}>
      <View style={styles.hero}>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Edit profile photos"
          onPress={() => router.push("/photos")}
          style={styles.ring}
        >
          <Avatar photoID={photos.data?.items[0]?.id} size={126} />
          <View style={styles.editBadge}>
            <Ionicons name="camera" size={20} color="white" />
          </View>
        </Pressable>
        <Text style={styles.name}>
          {user?.display_name}
          {age !== null ? ", " + age : ""}
        </Text>
        <Text style={styles.email}>{user?.email}</Text>
        <View style={styles.actions}>
          <Pressable
            accessibilityRole="button"
            onPress={() => router.push("/account")}
            style={styles.action}
          >
            <View style={styles.circle}>
              <Ionicons name="settings" size={26} color={c.muted} />
            </View>
            <Text style={styles.actionLabel}>SETTINGS</Text>
          </Pressable>
          <Pressable
            accessibilityRole="button"
            onPress={() => router.push("/photos")}
            style={styles.action}
          >
            <View
              style={[
                styles.circle,
                { backgroundColor: c.primary, width: 66, height: 66 },
              ]}
            >
              <Ionicons name="add" size={37} color="white" />
            </View>
            <Text style={styles.actionLabel}>ADD MEDIA</Text>
          </Pressable>
          <Pressable
            accessibilityRole="button"
            onPress={() => setEditing((v) => !v)}
            style={styles.action}
          >
            <View style={styles.circle}>
              <Ionicons name="pencil" size={25} color={c.muted} />
            </View>
            <Text style={styles.actionLabel}>EDIT PROFILE</Text>
          </Pressable>
        </View>
      </View>
      <Notice text={error || photos.error} error />
      <Notice text={notice} />
      {editing && (
        <Card>
          <Field
            label="Community display name"
            value={name}
            onChangeText={setName}
            maxLength={50}
          />
          <Field
            label="A little about you"
            value={bio}
            onChangeText={setBio}
            multiline
            maxLength={500}
          />
          <Text style={styles.section}>Interests</Text>
          <Notice text={catalog.error} error />
          <View style={s.row}>
            {catalog.data?.items.map((i) => (
              <Pressable
                key={i.id}
                accessibilityRole="checkbox"
                accessibilityState={{ checked: interests.includes(i.id) }}
                onPress={() =>
                  setInterests((current) =>
                    current.includes(i.id)
                      ? current.filter((v) => v !== i.id)
                      : [...current, i.id],
                  )
                }
                style={[
                  styles.interest,
                  interests.includes(i.id) && {
                    borderColor: c.primary,
                    backgroundColor: c.sage,
                  },
                ]}
              >
                <Text
                  style={{
                    color: interests.includes(i.id) ? c.primary : c.muted,
                  }}
                >
                  {i.name}
                </Text>
              </Pressable>
            ))}
          </View>
          <Button title="Save profile" onPress={save} busy={busy} />
          <Button title="Cancel" secondary onPress={() => setEditing(false)} />
        </Card>
      )}
      <View style={styles.prompt}>
        <Ionicons name="sparkles" size={25} color={c.primary} />
        <View style={{ flex: 1, gap: 5 }}>
          <Text style={styles.promptTitle}>
            Make your profile feel like you
          </Text>
          <Text style={styles.promptCopy}>
            Add your interests, photos, and what you’re looking for.
          </Text>
        </View>
      </View>
      <View style={styles.menu}>
        <MenuRow
          icon="options-outline"
          title="Discovery settings"
          detail="Your dating profile and preferences"
          onPress={() => router.push("/dating-settings")}
        />
        <MenuRow
          icon="images-outline"
          title="Edit photos"
          onPress={() => router.push("/photos")}
        />
        <MenuRow
          icon="document-text-outline"
          title="Your posts"
          onPress={() => router.push("/my-posts")}
        />
        <MenuRow
          icon="chatbox-outline"
          title="Your replies"
          onPress={() => router.push("/my-replies")}
        />
        <MenuRow
          icon="notifications-outline"
          title="Notification preferences"
          onPress={() => router.push("/notification-settings")}
        />
        <MenuRow
          icon="shield-checkmark-outline"
          title="Account & safety"
          detail="Sessions and blocked people"
          onPress={() => router.push("/account")}
        />
        {(user?.role !== "member" || user?.community_moderator) && (
          <MenuRow
            icon="shield-outline"
            title="Moderation"
            onPress={() => router.push("/admin")}
          />
        )}
        <MenuRow
          icon="book-outline"
          title="Community rules"
          onPress={() => router.push("/rules")}
        />
        <MenuRow
          icon="lock-closed-outline"
          title="Privacy & data"
          onPress={() => router.push("/privacy")}
        />
        <MenuRow
          icon="help-circle-outline"
          title="Help & feedback"
          onPress={() => router.push("/support")}
        />
        <MenuRow
          icon="log-out-outline"
          title={busy ? "Signing out…" : "Sign out"}
          onPress={logout}
        />
        <MenuRow
          icon="trash-outline"
          title="Delete account"
          danger
          onPress={() => router.push("/delete-account")}
        />
      </View>
    </Screen>
  );
}
const styles = StyleSheet.create({
  hero: { alignItems: "center", paddingTop: 12, gap: 13 },
  ring: {
    borderWidth: 4,
    borderColor: c.primary,
    borderRadius: 78,
    padding: 5,
  },
  editBadge: {
    position: "absolute",
    bottom: 0,
    right: 0,
    width: 34,
    height: 34,
    borderRadius: 17,
    backgroundColor: c.primary,
    borderWidth: 3,
    borderColor: "white",
    alignItems: "center",
    justifyContent: "center",
  },
  name: { fontSize: 28, fontWeight: "700", color: c.ink, textAlign: "center" },
  email: { fontSize: 13, color: c.muted },
  actions: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-around",
    width: "100%",
    paddingVertical: 18,
  },
  action: { alignItems: "center", gap: 10, minWidth: 88 },
  circle: {
    borderRadius: 40,
    width: 54,
    height: 54,
    backgroundColor: c.soft,
    alignItems: "center",
    justifyContent: "center",
  },
  actionLabel: {
    color: c.muted,
    fontSize: 10,
    fontWeight: "700",
    letterSpacing: 0.6,
  },
  section: { fontSize: 17, color: c.ink, fontWeight: "700" },
  interest: {
    borderWidth: 1,
    borderColor: c.line,
    borderRadius: 25,
    paddingHorizontal: 15,
    paddingVertical: 10,
  },
  menu: {
    borderWidth: 1,
    borderColor: c.line,
    borderRadius: 16,
    overflow: "hidden",
  },
  prompt: {
    flexDirection: "row",
    gap: 13,
    padding: 18,
    borderRadius: 14,
    backgroundColor: c.sage,
  },
  promptTitle: { fontWeight: "700", fontSize: 15, color: c.ink },
  promptCopy: { fontSize: 13, color: c.muted, lineHeight: 20 },
});
