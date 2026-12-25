import { useRef, useState } from "react";
import {
  Animated,
  PanResponder,
  Pressable,
  StyleSheet,
  Text,
  View,
  useWindowDimensions,
} from "react-native";
import { Image } from "../../platform/Image";
import { LinearGradient } from "../../platform/Gradient";
import { Ionicons } from "@react-native-vector-icons/ionicons/static";
import { router } from "../../navigation";
import { colors as c } from "../../theme";
import { photoSource } from "../../lib/api";
import { IconName } from "../../components/ui";
import { DatingProfile } from "./types";

export function RoundAction({
  icon,
  label,
  color,
  onPress,
  small = false,
  disabled = false,
}: {
  icon: IconName;
  label: string;
  color: string;
  onPress: () => void;
  small?: boolean;
  disabled?: boolean;
}) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      accessibilityState={{ disabled }}
      disabled={disabled}
      onPress={onPress}
      style={({ pressed }) => [
        styles.action,
        {
          width: small ? 48 : 56,
          height: small ? 48 : 56,
          opacity: disabled ? 0.35 : pressed ? 0.6 : 1,
          borderColor: c.line,
        },
      ]}
    >
      <Ionicons name={icon} size={small ? 24 : 28} color={color} />
    </Pressable>
  );
}
export function SwipeCard({
  profile: p,
  onDecide,
  onReconsider,
  nextProfile,
  imageSource = photoSource,
  disabled = false,
  reconsiderDisabled = false,
}: {
  profile: DatingProfile;
  nextProfile?: DatingProfile;
  imageSource?: typeof photoSource;
  disabled?: boolean;
  reconsiderDisabled?: boolean;
  onDecide: (action: "like" | "pass") => Promise<void>;
  onReconsider: () => void;
}) {
  const window = useWindowDimensions();
  const [deckWidth, setDeckWidth] = useState(0);
  const width = deckWidth || window.width;
  const [photo, setPhoto] = useState(0);
  const [busy, setBusy] = useState(false);
  const locked = useRef(false);
  const [x] = useState(() => new Animated.Value(0));
  const open = () => router.push("/dating-profile/" + p.id);
  const reset = () =>
    Animated.spring(x, {
      toValue: 0,
      useNativeDriver: true,
      friction: 7,
    }).start();
  async function decide(action: "like" | "pass") {
    if (locked.current || disabled) return;
    locked.current = true;
    setBusy(true);
    await new Promise<void>((resolve) =>
      Animated.timing(x, {
        toValue: (action === "like" ? 1 : -1) * (width + 200),
        duration: 220,
        useNativeDriver: true,
      }).start(() => resolve()),
    );
    try {
      await onDecide(action);
    } catch {
      reset();
      locked.current = false;
      setBusy(false);
    }
  }
  // PanResponder stores these callbacks; the lock is read only during touch events.
  const responder = PanResponder.create({
    onMoveShouldSetPanResponder: (_, g) =>
      !disabled &&
      !locked.current &&
      Math.abs(g.dx) > 10 &&
      Math.abs(g.dx) > Math.abs(g.dy) * 1.3,
    onPanResponderMove: (_, g) => x.setValue(g.dx),
    onPanResponderRelease: (_, g) => {
      if (Math.abs(g.dx) > Math.min(width * 0.25, 110))
        void decide(g.dx > 0 ? "like" : "pass");
      else reset();
    },
    onPanResponderTerminate: reset,
    onPanResponderTerminationRequest: () => false,
  });
  return (
    <View style={{ flex: 1 }}>
      <View style={styles.deck} onLayout={(event) => setDeckWidth(event.nativeEvent.layout.width)}>
        <View
          style={[styles.behind, { overflow: "hidden" }]}
          pointerEvents="none"
          accessibilityElementsHidden
          importantForAccessibility="no-hide-descendants"
        >
          {!!nextProfile?.photos[0] && (
            <Image
              source={imageSource(nextProfile.photos[0])}
              style={StyleSheet.absoluteFill}
              contentFit="cover"
              cachePolicy="memory"
            />
          )}
        </View>
        <Animated.View
          {...responder.panHandlers}
          style={[
            styles.card,
            {
              transform: [
                { translateX: x },
                {
                  rotate: x.interpolate({
                    inputRange: [-width, 0, width],
                    outputRange: ["-16deg", "0deg", "16deg"],
                  }),
                },
              ],
            },
          ]}
        >
          <Image
            source={imageSource(p.photos[photo])}
            style={StyleSheet.absoluteFill}
            contentFit="cover"
            cachePolicy="memory"
            accessibilityLabel={p.display_name + ", photo " + (photo + 1)}
          />
          <LinearGradient
            pointerEvents="none"
            colors={["transparent", "rgba(0,0,0,0.12)", "rgba(0,0,0,0.85)"]}
            locations={[0, 0.48, 1]}
            style={StyleSheet.absoluteFill}
          />
          <View style={styles.photoTaps}>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Previous photo"
              disabled={disabled || busy || photo === 0}
              style={{ flex: 1 }}
              onPress={() => setPhoto((v) => Math.max(0, v - 1))}
            />
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Next photo"
              disabled={disabled || busy || photo >= p.photos.length - 1}
              style={{ flex: 1 }}
              onPress={() =>
                setPhoto((v) => Math.min(p.photos.length - 1, v + 1))
              }
            />
          </View>
          <View pointerEvents="none" style={styles.indicators}>
            {p.photos.map((id, i) => (
              <View
                key={id}
                style={[
                  styles.indicator,
                  {
                    backgroundColor: i === photo ? "white" : "rgba(0,0,0,0.3)",
                  },
                ]}
              />
            ))}
          </View>
          <Animated.Text
            pointerEvents="none"
            style={[
              styles.stamp,
              {
                color: c.like,
                borderColor: c.like,
                left: 24,
                transform: [{ rotate: "-18deg" }],
                opacity: x.interpolate({
                  inputRange: [20, 100],
                  outputRange: [0, 1],
                  extrapolate: "clamp",
                }),
              },
            ]}
          >
            LIKE
          </Animated.Text>
          <Animated.Text
            pointerEvents="none"
            style={[
              styles.stamp,
              {
                color: c.primary,
                borderColor: c.primary,
                right: 24,
                transform: [{ rotate: "18deg" }],
                opacity: x.interpolate({
                  inputRange: [-100, -20],
                  outputRange: [1, 0],
                  extrapolate: "clamp",
                }),
              },
            ]}
          >
            NOPE
          </Animated.Text>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={"View " + p.display_name + "'s profile"}
            onPress={open}
            style={styles.details}
          >
            <View style={styles.nameRow}>
              <Text numberOfLines={2} style={styles.name}>
                {p.display_name}{" "}
                <Text style={{ fontWeight: "400" }}>{p.age}</Text>
              </Text>
              <Ionicons name="information-circle" size={28} color="white" />
            </View>
            <Text style={styles.intent}>
              {p.intention === "relationship"
                ? "Looking for a relationship"
                : p.intention === "casual"
                  ? "Keeping it casual"
                  : "Still figuring it out"}
            </Text>
            {!!p.bio && (
              <Text numberOfLines={2} style={styles.bio}>
                {p.bio}
              </Text>
            )}
            <View style={styles.tags}>
              {p.interests.slice(0, 3).map((i) => (
                <View
                  key={i}
                  style={[
                    styles.tag,
                    p.shared_interests.includes(i) && styles.shared,
                  ]}
                >
                  <Text style={styles.tagText}>{i}</Text>
                </View>
              ))}
            </View>
          </Pressable>
        </Animated.View>
      </View>
      <View style={styles.actions}>
        <RoundAction
          icon="refresh"
          label="Reconsider passed profiles"
          small
          color={c.muted}
          disabled={disabled || busy || reconsiderDisabled}
          onPress={onReconsider}
        />
        <RoundAction
          icon="close"
          label={"Pass on " + p.display_name}
          color={c.primary}
          disabled={disabled || busy}
          onPress={() => void decide("pass")}
        />
        <RoundAction
          icon="information"
          label="View full profile"
          small
          color={c.muted}
          disabled={disabled || busy}
          onPress={open}
        />
        <RoundAction
          icon="heart"
          label={"Like " + p.display_name}
          color={c.primary}
          disabled={disabled || busy}
          onPress={() => void decide("like")}
        />
        <RoundAction
          icon="shield-checkmark-outline"
          label="Report or block"
          small
          color={c.muted}
          disabled={disabled || busy}
          onPress={() =>
            router.push({ pathname: "/report", params: { user_id: p.id } })
          }
        />
      </View>
    </View>
  );
}
const styles = StyleSheet.create({
  deck: {
    flex: 1,
    marginHorizontal: 16,
    marginTop: 8,
    marginBottom: 4,
    minHeight: 290,
  },
  behind: {
    position: "absolute",
    top: 9,
    bottom: -5,
    left: 8,
    right: 8,
    borderRadius: 16,
    backgroundColor: "#E7E8EC",
  },
  card: {
    flex: 1,
    borderRadius: 16,
    overflow: "hidden",
    backgroundColor: "#40434B",
  },
  photoTaps: {
    position: "absolute",
    top: 0,
    left: 0,
    right: 0,
    flexDirection: "row",
    bottom: 170,
  },
  indicators: {
    position: "absolute",
    top: 8,
    left: 8,
    right: 8,
    flexDirection: "row",
    gap: 4,
  },
  indicator: { height: 4, flex: 1, borderRadius: 4 },
  details: {
    position: "absolute",
    bottom: 0,
    left: 0,
    right: 0,
    padding: 18,
    gap: 8,
  },
  nameRow: { flexDirection: "row", alignItems: "center", gap: 12 },
  name: {
    flex: 1,
    color: "white",
    fontSize: 28,
    lineHeight: 36,
    fontWeight: "500",
    letterSpacing: 0,
  },
  intent: { fontSize: 15, color: "white", fontWeight: "600" },
  bio: { fontSize: 15, lineHeight: 21, color: "#F6F6F6" },
  tags: { flexDirection: "row", flexWrap: "wrap", gap: 6, marginTop: 3 },
  tag: {
    borderRadius: 20,
    backgroundColor: "rgba(255,255,255,0.16)",
    borderColor: "rgba(255,255,255,0.5)",
    borderWidth: 1,
    paddingHorizontal: 11,
    paddingVertical: 6,
  },
  shared: { borderColor: c.like, backgroundColor: "rgba(22,205,165,0.2)" },
  tagText: { color: "white", fontSize: 12, fontWeight: "600" },
  stamp: {
    position: "absolute",
    top: 50,
    borderWidth: 4,
    borderRadius: 6,
    paddingHorizontal: 12,
    fontSize: 38,
    fontWeight: "900",
  },
  actions: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-evenly",
    paddingVertical: 16,
    paddingHorizontal: 7,
  },
  action: {
    borderRadius: 40,
    backgroundColor: c.card,
    alignItems: "center",
    justifyContent: "center",
    borderWidth: 1,
    elevation: 0,
    shadowColor: "#27303F",
    shadowOffset: { width: 0, height: 4 },
    shadowOpacity: 0,
    shadowRadius: 9,
  },
});
