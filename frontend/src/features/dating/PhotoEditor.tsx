import { useEffect, useState } from "react";
import { Pressable, Text, View, StyleSheet } from "react-native";
import { Ionicons } from "@react-native-vector-icons/ionicons/static";
import { colors as c } from "../../theme";
import { Image } from "../../platform/Image";
import { pickPhoto } from "../../platform/photoPicker";
import { Body, Button, Notice, Loading, IconButton } from "../../components/ui";
import { api, message, Page, photoSource } from "../../lib/api";
import { useResource } from "../../lib/useResource";

export function PhotoEditor({
  onReadyChange,
  disabled = false,
}: {
  onReadyChange?: (ready: boolean) => void;
  disabled?: boolean;
}) {
  const photos = useResource<Page<{ id: string }>>("/me/photos", { live: true });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [gridWidth, setGridWidth] = useState(0);
  // Explicit dimensions avoid Android collapsing absolute-positioned photo
  // children when a percentage/aspect-ratio tile wraps onto a second row.
  const tileWidth = Math.max(0, Math.floor((gridWidth - 16) / 3));
  const tileSize = { width: tileWidth, height: Math.round(tileWidth * 4 / 3) };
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
      const form = await pickPhoto();
      if (!form) return;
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
    <View style={{ gap: 12 }}>
      <Notice text={error || photos.error} error />
      {photos.loading && <Loading />}
      {!!photos.error && <Button title="Retry loading photos" secondary onPress={photos.refresh} />}
      <View onLayout={({ nativeEvent }) => setGridWidth(nativeEvent.layout.width)} style={styles.grid}>
        {tileWidth > 0 && photos.data?.items.map((photo, index) => (
          <View key={photo.id} style={[styles.tile, tileSize]}>
            <Image accessibilityLabel={"Your profile photo " + (index + 1)} source={photoSource(photo.id)} style={StyleSheet.absoluteFill} contentFit="cover" cachePolicy="none" />
            <View style={styles.remove}>
              <IconButton icon="close" size={20} color="white" label={"Remove photo " + (index + 1)} disabled={busy || disabled} onPress={() => remove(photo.id)} />
            </View>
            {index === 0 && <Text style={styles.caption}>Main photo</Text>}
          </View>
        ))}
        {tileWidth > 0 && count < 6 && !photos.error && !photos.loading && (
          <Pressable accessibilityRole="button" accessibilityLabel="Add a profile photo" accessibilityState={{ disabled: busy || disabled }} disabled={busy || disabled} onPress={add} android_ripple={{ color: c.primary + "1F" }} style={[styles.tile, tileSize, styles.add]}>
            {busy ? <Loading /> : <Ionicons name="add" size={28} color={c.primary} />}
            <Text style={{ fontSize: 14, fontWeight: "500", color: c.primary }}>Add photo</Text>
          </Pressable>
        )}
      </View>
      <Body muted>{count}/6 photos · {count === 0 ? "Add at least one to get started." : "Your first photo is your main photo."}</Body>
    </View>
  );
}
const styles = StyleSheet.create({
  grid: { flexDirection: "row", flexWrap: "wrap", gap: 8 },
  tile: { borderRadius: 12, overflow: "hidden", backgroundColor: c.surfaceContainer },
  add: { justifyContent: "center", alignItems: "center", gap: 8, borderWidth: 1, borderColor: c.outline, borderStyle: "dashed" },
  remove: { position: "absolute", top: 0, right: 0, borderBottomLeftRadius: 24, backgroundColor: "rgba(0,0,0,0.6)" },
  caption: { position: "absolute", bottom: 0, left: 0, right: 0, padding: 8, backgroundColor: "rgba(0,0,0,0.6)", fontSize: 12, color: "white" },
});
