import { useState } from "react";
import { router } from "expo-router";
import { Pressable, Text, View } from "react-native";
import {
  Screen,
  Card,
  Body,
  Button,
  Field,
  Notice,
  s,
} from "../../components/ui";
import { useAuth } from "../../features/auth/AuthProvider";
import { api, message, Page } from "../../lib/api";
import { useResource } from "../../lib/useResource";
import { colors as c } from "../../theme";
export default function Profile() {
  const { user, refresh, signOut } = useAuth();
  const catalog = useResource<Page<{ id: string; name: string }>>("/interests");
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
      setNotice("Your community profile is updated.");
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  async function logout() {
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
  return (
    <Screen
      title="Your little corner."
      subtitle="Your interests. Your visibility. Your choice."
    >
      <Card>
        <Body muted>{user?.email} · email verified</Body>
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
        <Body>Choose your interests</Body>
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
              style={{
                padding: 12,
                backgroundColor: interests.includes(i.id) ? c.sage : c.soft,
                borderRadius: 24,
              }}
            >
              <Text style={{ color: c.ink }}>{i.name}</Text>
            </Pressable>
          ))}
        </View>
        <Notice text={error} error />
        <Notice text={notice} />
        <Button title="Save community profile" onPress={save} busy={busy} />
      </Card>
      <Button
        title="Your replies"
        secondary
        onPress={() => router.push("/my-replies")}
      />
      <Button
        title="Your posts"
        secondary
        onPress={() => router.push("/my-posts")}
      />
      <Button
        title="Dating profile & preferences"
        secondary
        onPress={() => router.push("/dating-settings")}
      />
      <Button
        title="Private photos"
        secondary
        onPress={() => router.push("/photos")}
      />
      <Button
        title="Account, sessions & blocked people"
        secondary
        onPress={() => router.push("/account")}
      />
      <Button
        title="Community rules"
        secondary
        onPress={() => router.push("/rules")}
      />
      {(user?.role !== "member" || user?.community_moderator) && (
        <Button
          title="Moderation"
          secondary
          onPress={() => router.push("/admin")}
        />
      )}
      <Button
        title="Notification preferences"
        secondary
        onPress={() => router.push("/notification-settings")}
      />
      <Button
        title="Privacy & data"
        secondary
        onPress={() => router.push("/privacy")}
      />
      <Button
        title="Support & feedback"
        secondary
        onPress={() => router.push("/support")}
      />
      <Button
        title="Delete account"
        secondary
        onPress={() => router.push("/delete-account")}
      />
      <Button title="Sign out" secondary onPress={logout} disabled={busy} />
    </Screen>
  );
}
