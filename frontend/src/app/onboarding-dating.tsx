import { useState } from "react";
import { Redirect, router } from "expo-router";
import { View } from "react-native";
import {
  AppHeader, Body, Button, Label, Loading, Notice, Screen,
} from "../components/ui";
import { useAuth } from "../features/auth/AuthProvider";
import { DatingProfileForm } from "../features/dating/DatingProfileForm";
import { PhotoEditor } from "../features/dating/PhotoEditor";
import type { DatingSettings } from "../features/dating/types";
import { message } from "../lib/api";
import { useResource } from "../lib/useResource";

export default function DatingOnboarding() {
  const { user, loading, signOut } = useAuth();
  const profile = useResource<DatingSettings | null>(
    user?.onboarded ? "/me/dating-profile" : null,
  );
  const [photoReady, setPhotoReady] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  if (loading) return <Loading />;
  if (!user) return <Redirect href="/sign-in" />;
  if (!user.onboarded) return <Redirect href="/onboarding" />;

  async function leave() {
    setSaving(true);
    setError("");
    try {
      await signOut();
      router.replace("/sign-in");
    } catch (err) {
      setError(message(err));
    } finally {
      setSaving(false);
    }
  }

  return (
    <Screen
      title="Your profile"
      subtitle="Step 2 of 2. A photo, a little about you, and who you want to meet."
      header={<AppHeader title="Your profile" right={<View style={{ width: 44 }} />} />}
    >
      {profile.loading ? (
        <Loading />
      ) : profile.error ? (
        <>
          <Notice text={profile.error} error />
          <Button title="Try again" onPress={profile.refresh} />
        </>
      ) : (
        <>
          <Label>Your photos</Label>
          <Body muted>One photo is enough to start. You can add up to six.</Body>
          <PhotoEditor onReadyChange={setPhotoReady} disabled={saving} />
          <DatingProfileForm
            initial={profile.data}
            onboarding
            photoReady={photoReady}
            onSavingChange={setSaving}
            onSaved={() => router.replace("/(tabs)/discover")}
          />
        </>
      )}
      <Notice text={error} error />
      <Button title="Sign out" secondary disabled={saving} onPress={leave} />
    </Screen>
  );
}
