import { useState } from "react";
import { Image } from "react-native";
import { Redirect, router } from "expo-router";
import * as ImagePicker from "expo-image-picker";
import { Screen, Card, Body, Button, Notice, Loading } from "../components/ui";
import { api, message, Page, photoSource } from "../lib/api";
import { useResource } from "../lib/useResource";
import { useAuth } from "../features/auth/AuthProvider";
export default function Photos() {
  const { user, loading } = useAuth();
  const photos = useResource<Page<{ id: string }>>(
    user?.onboarded ? "/me/photos" : null,
  );
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  if (loading) return <Loading />;
  if (!user?.onboarded) return <Redirect href="/" />;
  async function add() {
    setError("");
    try {
      const selected = await ImagePicker.launchImageLibraryAsync({
        mediaTypes: ["images"],
        allowsEditing: true,
        quality: 0.8,
      });
      if (selected.canceled) return;
      setBusy(true);
      const asset = selected.assets[0];
      const form = new FormData();
      form.append(
        "photo",
        asset.file ??
          ({
            uri: asset.uri,
            name: asset.fileName ?? "profile.jpg",
            type: asset.mimeType ?? "image/jpeg",
          } as unknown as Blob),
      );
      await api("/me/photos", { method: "POST", body: form });
      await photos.refresh();
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  async function remove(id: string) {
    setBusy(true);
    setError("");
    try {
      await api(`/me/photos/${id}`, { method: "DELETE" });
      await photos.refresh();
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <Screen
      title="A face to the name."
      subtitle="Up to six photos. Only your dating profile uses these photos."
    >
      <Notice text={error || photos.error} error />
      {photos.loading && <Loading />}
      {photos.data?.items.map((p) => (
        <Card key={p.id}>
          <Image
            accessibilityLabel="Your private profile photo"
            source={photoSource(p.id)}
            style={{ width: "100%", height: 260, borderRadius: 14 }}
            resizeMode="cover"
          />
          <Button
            title="Remove photo"
            secondary
            disabled={busy}
            onPress={() => remove(p.id)}
          />
        </Card>
      ))}
      {!photos.loading && !photos.data?.items.length && (
        <Card>
          <Body>Your photo collection is empty.</Body>
        </Card>
      )}
      <Button
        title="Choose a photo"
        onPress={add}
        busy={busy}
        disabled={(photos.data?.items.length ?? 0) >= 6}
      />
      <Button
        title="Back to profile"
        secondary
        onPress={() => router.replace("/(tabs)/profile")}
      />
    </Screen>
  );
}
