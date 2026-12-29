import { useState } from "react";
import {
  Animated,
  type GestureResponderEvent,
  Platform,
  Pressable,
  StyleSheet,
  Text,
  View,
} from "react-native";
import { Image } from "../../platform/Image";
import { LinearGradient } from "../../platform/Gradient";
import { Ionicons } from "@react-native-vector-icons/ionicons/static";
import { router } from "../../navigation";
import { colors as c } from "../../theme";
import { photoSource } from "../../lib/api";
import { IconName } from "../../components/ui";
import { DatingProfile } from "./types";
import { useProfileGestures, type ProfilePaging } from "./useProfileGestures";

function RoundAction({
  icon,
  label,
  onPress,
  small = false,
  disabled = false,
}: {
  icon: IconName;
  label: string;
  onPress: (event: GestureResponderEvent) => void;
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
          width: small ? 44 : 50,
          height: small ? 44 : 50,
          opacity: disabled ? 0.35 : pressed ? 0.6 : 1,
          backgroundColor: icon === "heart" ? c.primary : "rgba(18,16,20,0.58)",
        },
      ]}
    >
      <Ionicons name={icon} size={small ? 24 : 28} color="white" />
    </Pressable>
  );
}

function Summary({ profile: p }: { profile: DatingProfile }) {
  return (
    <>
      <View style={styles.nameRow}>
        <Text numberOfLines={2} style={styles.name}>
          {p.display_name} <Text style={{ fontWeight: "400" }}>{p.age}</Text>
        </Text>
        <Ionicons name="chevron-forward" size={22} color="white" />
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
    </>
  );
}

function Scrim() {
  return (
    <LinearGradient
      pointerEvents="none"
      colors={[
        "rgba(0,0,0,0.24)",
        "transparent",
        "rgba(0,0,0,0.18)",
        "rgba(0,0,0,0.9)",
      ]}
      locations={[0, 0.22, 0.51, 1]}
      style={StyleSheet.absoluteFill}
    />
  );
}

type Props = ProfilePaging & {
  imageSource?: typeof photoSource;
  reconsiderDisabled?: boolean;
  onReconsider: () => void;
};

export function SwipeCard(props: Props) {
  const {
    profile: p,
    nextProfile,
    previousProfile,
    onReconsider,
    imageSource = photoSource,
    disabled,
    reconsiderDisabled,
  } = props;
  const {
    viewport,
    setSize,
    height,
    width,
    x,
    y,
    busy,
    move,
    onTap,
    panHandlers,
  } = useProfileGestures(props);
  const [photo, setPhoto] = useState(0);
  const open = () => router.push("/dating-profile/" + p.id);
  const afterDecision = nextProfile ?? previousProfile;
  const inactive = disabled || busy || !height;
  const compact = height < 550;
  const landscape = height < 280;
  const details = [
    styles.details,
    compact && styles.narrow,
    landscape && styles.shortDetails,
  ];
  const preview = (person: DatingProfile | undefined, top: number) =>
    person && height > 0 ? (
      <View
        style={[styles.preview, { top, height }]}
        pointerEvents="none"
        aria-hidden
        importantForAccessibility="no-hide-descendants"
      >
        <Image
          source={imageSource(person.photos[0])}
          style={StyleSheet.absoluteFill}
          contentFit="cover"
          cachePolicy="memory"
        />
        <Scrim />
        <View style={details}>
          <Summary profile={person} />
        </View>
      </View>
    ) : null;

  return (
    <View
      ref={viewport}
      {...panHandlers}
      style={styles.deck}
      onLayout={({ nativeEvent: { layout } }) =>
        setSize({ width: layout.width, height: layout.height })
      }
    >
      {afterDecision && (
        <Animated.View
          pointerEvents="none"
          style={[
            StyleSheet.absoluteFill,
            {
              opacity: x.interpolate({
                inputRange: [-5, 0, 5],
                outputRange: [1, 0, 1],
                extrapolate: "clamp",
              }),
            },
          ]}
        >
          <Image
            source={imageSource(afterDecision.photos[0])}
            style={StyleSheet.absoluteFill}
            contentFit="cover"
            cachePolicy="memory"
          />
        </Animated.View>
      )}
      <Animated.View
        style={[StyleSheet.absoluteFill, { transform: [{ translateY: y }] }]}
      >
        {preview(previousProfile, -height)}
        {preview(nextProfile, height)}
        <Animated.View
          style={[
            styles.card,
            {
              transform: [
                { translateX: x },
                {
                  rotate: x.interpolate({
                    inputRange: [-(width || 1), 0, width || 1],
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

          <Scrim />
          <View style={styles.photoTaps}>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Previous photo"
              disabled={inactive || photo === 0}
              style={{ flex: 1 }}
              onPress={onTap(() => setPhoto((v) => Math.max(0, v - 1)))}
            />
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Next photo"
              disabled={inactive || photo >= p.photos.length - 1}
              style={{ flex: 1 }}
              onPress={onTap(() =>
                setPhoto((v) => Math.min(p.photos.length - 1, v + 1)),
              )}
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
                color: "#6DFFC2",
                borderColor: "#6DFFC2",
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
                color: "#FF8095",
                borderColor: "#FF8095",
                right: 80,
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
            disabled={inactive}
            onPress={onTap(open)}
            style={details}
          >
            <Summary profile={p} />
          </Pressable>
        </Animated.View>
        <View
          style={[
            styles.actions,
            compact && styles.compactActions,
            landscape && styles.shortActions,
          ]}
        >
          <RoundAction
            icon="heart"
            label={"Like " + p.display_name}
            disabled={inactive}
            onPress={onTap(() => void move("like"))}
          />
          <RoundAction
            icon="close"
            label={"Pass on " + p.display_name}
            disabled={inactive}
            onPress={onTap(() => void move("pass"))}
          />
          <RoundAction
            icon="information"
            label="View full profile"
            small
            disabled={inactive}
            onPress={onTap(open)}
          />
          <RoundAction
            icon="refresh"
            label="Reconsider passed profiles"
            small
            disabled={inactive || reconsiderDisabled}
            onPress={onTap(onReconsider)}
          />
          <RoundAction
            icon="shield-checkmark-outline"
            label="Report or block"
            small
            disabled={inactive}
            onPress={onTap(() =>
              router.push({ pathname: "/report", params: { user_id: p.id } }),
            )}
          />
        </View>
      </Animated.View>
    </View>
  );
}
const styles = StyleSheet.create({
  deck: {
    flex: 1,
    overflow: "hidden",
    backgroundColor: "#242329",
    ...Platform.select({ web: { touchAction: "none", userSelect: "none" } }),
  },
  preview: {
    position: "absolute",
    left: 0,
    right: 0,
    backgroundColor: "#40434B",
  },
  card: { flex: 1, overflow: "hidden", backgroundColor: "#40434B" },
  photoTaps: {
    position: "absolute",
    top: 0,
    left: 0,
    right: 0,
    flexDirection: "row",
    bottom: 100,
  },
  indicators: {
    position: "absolute",
    top: 12,
    left: 8,
    right: 8,
    flexDirection: "row",
    gap: 4,
  },
  indicator: { height: 3, flex: 1, borderRadius: 4 },
  details: {
    position: "absolute",
    bottom: 0,
    left: 0,
    right: 0,
    padding: 18,
    gap: 8,
  },
  narrow: { right: 62 },
  shortDetails: { right: 120, gap: 3, paddingVertical: 8 },
  nameRow: { flexDirection: "row", alignItems: "center", gap: 12 },
  name: {
    flex: 1,
    color: "white",
    fontSize: 32,
    lineHeight: 36,
    fontWeight: "600",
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
  shared: { borderColor: "#6DFFC2", backgroundColor: "rgba(22,205,165,0.2)" },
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
    position: "absolute",
    right: 12,
    top: 30,
    alignItems: "center",
    gap: 12,
  },
  compactActions: { gap: 4, top: 22 },
  shortActions: {
    flexWrap: "wrap-reverse",
    height: 150,
    width: 106,
    alignContent: "flex-start",
  },
  action: {
    borderRadius: 40,
    alignItems: "center",
    justifyContent: "center",
    borderWidth: 1,
    borderColor: "rgba(255,255,255,0.24)",
  },
});
