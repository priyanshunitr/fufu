import { useEffect, useState } from "react";
import { Image } from "expo-image";
import * as ImagePicker from "expo-image-picker";
import { File } from "expo-file-system";
import { Card, Body, Button, Notice, Loading } from "../../components/ui";
import { api, message, Page, photoSource } from "../../lib/api";
import { useResource } from "../../lib/useResource";

export function PhotoEditor({
  onReadyChange,
  disabled = false,
}: {
  onReadyChange?: (ready: boolean) => void;
  disabled?: boolean;
}) {
  const photos = useResource<Page<{ id: string }>>("/me/photos");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const count = photos.data?.items.length ?? 0;
  const ready = !busy && !photos.loading && !photos.error && count > 0;
  useEffect(() => {
    onReadyChange?.(ready);
  }, [onReadyChange, ready]);
  async function add() {
    if (busy || disabled) return;
    setBusy(true);
    setError("");
    try {
      const selected = await ImagePicker.launchImageLibraryAsync({
        mediaTypes: ["images"],
        allowsEditing: true,
        quality: 0.8,
      });
      if (selected.canceled) return;
      const asset = selected.assets[0];
      const form = new FormData();
      // Expo's native fetch needs a Blob-compatible file, not a URI descriptor.
      form.append("photo", asset.file ?? new File(asset.uri));
      await api("/me/photos", { method: "POST", body: form });
      await photos.refresh();
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  async function remove(id: string) {
    if (busy || disabled) return;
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
    <>
      <Notice text={error || photos.error} error />
      {photos.loading && <Loading />}
      {!!photos.error && <Button title="Retry loading photos" secondary onPress={photos.refresh} />}
      {photos.data?.items.map((p) => (
        <Card key={p.id}>
          <Image
            accessibilityLabel="Your private profile photo"
            source={photoSource(p.id)}
            style={{ width: "100%", height: 260, borderRadius: 14 }}
            contentFit="cover"
            cachePolicy="none"
          />
          <Button
            title="Remove photo"
            secondary
            disabled={busy || disabled}
            onPress={() => remove(p.id)}
          />
        </Card>
      ))}
      {!photos.loading && !photos.error && count === 0 && (
        <Card>
          <Body>Add at least one photo so people can see who they are meeting.</Body>
        </Card>
      )}
      <Button
        title={count ? "Add another photo" : "Choose a photo"}
        onPress={add}
        busy={busy}
        disabled={disabled || photos.loading || !!photos.error || count >= 6}
      />
    </>
  );
}
