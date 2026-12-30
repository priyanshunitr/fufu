import { useCallback, useState } from "react";
import { router, useFocusEffect } from "../../navigation";
import {
  ActivityIndicator,
  Pressable,
  StyleSheet,
  Text,
  View,
} from "react-native";
import { Ionicons } from "@react-native-vector-icons/ionicons/static";
import {
  Screen,
  AppHeader,
  Card,
  Button,
  ChoiceChip,
  Field,
  Notice,
  MenuRow,
  s,
} from "../../components/ui";
import { useAuth } from "../../features/auth/AuthProvider";
import { Avatar } from "../../features/dating/Avatar";
import { api, message, Page } from "../../lib/api";
import { useResource } from "../../lib/useResource";
import { colors as c, type } from "../../theme";
export default function Profile() {
  const { user, refresh, signOut } = useAuth();
  const catalog = useResource<Page<{ id: string; name: string }>>("/interests");
  const photos = useResource<Page<{ id: string }>>("/me/photos", {
    live: true,
  });
  useFocusEffect(
    useCallback(() => {
      void refresh().catch(() => {});
    }, [refresh]),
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
    <Screen title="Profile" header={<AppHeader title="Profile" />}>
      <View style={styles.hero}>
        <View style={styles.identity}>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Edit profile photos"
            onPress={() => router.push("/photos")}
            style={styles.ring}
          >
            {photos.loading ? (
              <ActivityIndicator
                color={c.ember}
                accessibilityLabel="Loading photos"
              />
            ) : (
              <Avatar photoID={photos.data?.items[0]?.id} size={86} />
            )}
            <View style={styles.editBadge}>
              <Ionicons name="camera" size={18} color={c.ink} />
            </View>
          </Pressable>
          <View style={{ flex: 1, gap: 4 }}>
            <Text style={styles.name}>
              {user?.display_name}
              {age !== null ? ", " + age : ""}
            </Text>
            <Text style={styles.email}>{user?.email}</Text>
          </View>
        </View>
        {!photos.loading && !photos.error && !photos.data?.items.length && (
          <Text style={s.body}>Add a photo to appear in Discover.</Text>
        )}
        {!!photos.error && (
          <Button title="Retry photos" secondary onPress={photos.refresh} />
        )}
        <View style={styles.actions}>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Settings"
            onPress={() => router.push("/account")}
            style={styles.action}
          >
            <Ionicons name="settings-outline" size={20} color={c.ink} />
            <Text style={styles.actionLabel}>Settings</Text>
          </Pressable>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Add photo"
            onPress={() => router.push("/photos")}
            style={styles.action}
          >
            <Ionicons name="add" size={22} color={c.ink} />
            <Text style={styles.actionLabel}>Add photo</Text>
          </Pressable>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Edit profile"
            accessibilityState={{ expanded: editing }}
            aria-expanded={editing}
            onPress={() => {
              if (!editing) {
                setName(user?.display_name ?? "");
                setBio(user?.bio ?? "");
                setInterests(user?.interests ?? []);
              }
              setEditing(!editing);
            }}
            style={[styles.action, { backgroundColor: c.orange }]}
          >
            <Ionicons name="pencil" size={19} color={c.ink} />
            <Text style={styles.actionLabel}>Edit profile</Text>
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
              <ChoiceChip
                key={i.id}
                label={i.name}
                multiple
                selected={interests.includes(i.id)}
                onPress={() =>
                  setInterests((current) =>
                    current.includes(i.id)
                      ? current.filter((v) => v !== i.id)
                      : [...current, i.id],
                  )
                }
              />
            ))}
          </View>
          <Button title="Save profile" onPress={save} busy={busy} />
          <Button title="Cancel" secondary onPress={() => setEditing(false)} />
        </Card>
      )}
      <View style={styles.menu}>
        <Text style={styles.section}>Dating</Text>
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
        <Text style={styles.section}>Community</Text>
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
        <Text style={styles.section}>Account</Text>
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
        <Text style={styles.section}>Help & privacy</Text>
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
  hero: { gap: 22, paddingTop: 6 },
  identity: { flexDirection: "row", alignItems: "center", gap: 18 },
  ring: {
    width: 88,
    minHeight: 88,
    alignItems: "center",
    justifyContent: "center",
  },
  editBadge: {
    position: "absolute",
    bottom: 0,
    right: 0,
    width: 34,
    height: 34,
    borderRadius: 17,
    backgroundColor: c.orange,
    borderWidth: 3,
    borderColor: c.background,
    alignItems: "center",
    justifyContent: "center",
  },
  name: {
    ...type.headline,
    fontSize: 27,
    lineHeight: 33,
    color: c.ink,
    letterSpacing: -1,
  },
  email: { fontSize: 15, lineHeight: 21, color: c.muted },
  actions: { flexDirection: "row", gap: 8, flexWrap: "wrap" },
  action: {
    flexGrow: 1,
    flexBasis: 86,
    paddingVertical: 12,
    gap: 6,
    alignItems: "center",
    justifyContent: "center",
    borderRadius: 12,
    backgroundColor: c.soft,
  },
  actionLabel: {
    fontSize: 14,
    fontWeight: "700",
    letterSpacing: -0.3,
    color: c.ink,
    textAlign: "center",
  },
  section: { ...type.section, color: c.ink, marginTop: 18, marginBottom: 6 },
  menu: { paddingBottom: 12 },
});
