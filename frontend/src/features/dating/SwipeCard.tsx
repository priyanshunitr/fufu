import { useState } from "react";
import {
  Animated,
  ScrollView,
  useWindowDimensions,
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
import { colors as c, type } from "../../theme";
import { photoSource } from "../../lib/api";
import { Button, IconButton, IconName } from "../../components/ui";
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
          width: small ? 44 : 52,
          height: small ? 44 : 52,
          opacity: disabled ? 0.35 : pressed ? 0.6 : 1,
          backgroundColor:
            icon === "heart"
              ? c.orange
              : icon === "close"
                ? "white"
                : "rgba(16,15,14,0.78)",
        },
      ]}
    >
      <Ionicons
        name={icon}
        size={small ? 22 : 28}
        color={small ? "white" : c.ink}
      />
    </Pressable>
  );
}

function Summary({
  profile: p,
  split,
  compact,
}: {
  profile: DatingProfile;
  split: boolean;
  compact: boolean;
}) {
  return (
    <>
      <View style={styles.nameRow}>
        <Text
          numberOfLines={compact ? 1 : 2}
          style={[styles.name, compact && { fontSize: 30, lineHeight: 35 }]}
        >
          {p.display_name}{" "}
          <Text style={{ fontWeight: "400", letterSpacing: -1 }}>{p.age}</Text>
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
      {!split && !!p.bio && (
        <Text numberOfLines={compact ? 1 : 2} style={styles.bio}>
          {p.bio}
        </Text>
      )}
      {!split && !!p.interests.length && (
        <Text style={styles.tagText} numberOfLines={1}>
          {p.interests.slice(0, 3).map((interest, i) => (
            <Text key={interest}>
              {i > 0 && <Text style={{ color: c.orange }}> • </Text>}
              <Text
                style={
                  p.shared_interests.includes(interest) && { color: "#FFB67F" }
                }
              >
                {interest}
              </Text>
            </Text>
          ))}
        </Text>
      )}
    </>
  );
}

function Scrim() {
  return (
    <LinearGradient
      pointerEvents="none"
      colors={[
        "rgba(0,0,0,0.32)",
        "transparent",
        "rgba(0,0,0,0.08)",
        "rgba(0,0,0,0.68)",
        "rgba(0,0,0,0.95)",
      ]}
      locations={[0, 0.16, 0.46, 0.76, 1]}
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
  const screen = useWindowDimensions();
  const split = Platform.OS === "web" && screen.width >= 980;
  const compact = height < 550 || screen.width < 365 || screen.fontScale > 1.25;
  const landscape = height < 280;
  // In a short, wide viewport keep the portrait beside the caption. Scaling it
  // to the entire width would crop the face out of most portrait photos.
  const sideBySide = height > 0 && width >= 510 && width > height * 1.32;
  const portraitWidth = Math.min(height * 0.93, width * 0.44);
  const photoStyle = sideBySide
    ? [StyleSheet.absoluteFill, { right: width - portraitWidth }]
    : StyleSheet.absoluteFill;
  const details = [
    styles.details,
    compact && styles.narrow,
    landscape && styles.shortDetails,
    sideBySide && {
      left: portraitWidth,
      top: 0,
      right: landscape ? 124 : 76,
      justifyContent: "center" as const,
    },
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
          style={photoStyle}
          contentFit="cover"
          cachePolicy="memory"
        />
        {!sideBySide && <Scrim />}
        <View style={details}>
          <Summary profile={person} split={split} compact={compact} />
        </View>
      </View>
    ) : null;

  return (
    <View style={{ flex: 1, flexDirection: "row" }}>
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
              style={photoStyle}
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
              style={photoStyle}
              contentFit="cover"
              cachePolicy="memory"
              accessibilityLabel={p.display_name + ", photo " + (photo + 1)}
            />

            {!sideBySide && <Scrim />}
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
            <View
              pointerEvents="none"
              style={[
                styles.indicators,
                sideBySide && { right: width - portraitWidth + 8 },
              ]}
            >
              {p.photos.map((id, i) => (
                <View
                  key={id}
                  style={[
                    styles.indicator,
                    {
                      backgroundColor:
                        i === photo ? "white" : "rgba(255,255,255,0.38)",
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
                  color: "#FF9C48",
                  borderColor: "#FF9C48",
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
                  color: "#FFFFFF",
                  borderColor: "#FFFFFF",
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
              <Summary profile={p} split={split} compact={compact} />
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
      {split && (
        <View style={{ width: 292, paddingHorizontal: 24, paddingTop: 20 }}>
          <ScrollView contentContainerStyle={{ gap: 24, paddingBottom: 20 }}>
            <View style={{ gap: 10 }}>
              <Text style={styles.section}>About {p.display_name}</Text>
              {!!p.bio && <Text style={styles.paragraph}>{p.bio}</Text>}
            </View>
            {!!p.prompt && (
              <View
                style={{
                  gap: 8,
                  borderLeftWidth: 3,
                  borderColor: c.orange,
                  paddingLeft: 14,
                }}
              >
                <Text style={styles.section}>Ask me about</Text>
                <Text style={styles.paragraph}>{p.prompt}</Text>
              </View>
            )}
            {!!p.interests.length && (
              <View style={{ gap: 10 }}>
                <Text style={styles.section}>Interests</Text>
                <Text style={styles.paragraph}>
                  {p.interests.join("  ·  ")}
                </Text>
                {!!p.shared_interests.length && (
                  <Text style={{ ...type.label, color: c.ember }}>
                    In common · {p.shared_interests.join(", ")}
                  </Text>
                )}
              </View>
            )}
            <Button
              title="Open profile"
              secondary
              onPress={open}
              disabled={inactive}
            />
          </ScrollView>
          <View
            style={{
              flexDirection: "row",
              alignItems: "center",
              gap: 6,
              borderTopWidth: 1,
              borderColor: c.line,
              paddingVertical: 14,
            }}
          >
            <Text style={{ ...type.label, color: c.muted, flex: 1 }}>
              Browse
            </Text>
            <IconButton
              icon="arrow-up"
              label="Previous profile"
              disabled={inactive || !previousProfile}
              onPress={() => void move(-1)}
            />
            <IconButton
              icon="arrow-down"
              label="Next profile"
              disabled={inactive || !nextProfile}
              onPress={() => void move(1)}
            />
          </View>
        </View>
      )}
    </View>
  );
}
const styles = StyleSheet.create({
  section: { ...type.section, color: c.ink },
  paragraph: { ...type.body, color: c.muted },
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
    backgroundColor: c.ink,
  },
  card: { flex: 1, overflow: "hidden", backgroundColor: c.ink },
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
    padding: 22,
    paddingBottom: 28,
    gap: 9,
  },
  narrow: { right: 64, padding: 14, gap: 5 },
  shortDetails: { right: 120, gap: 3, paddingVertical: 8 },
  nameRow: { flexDirection: "row", alignItems: "center", gap: 12 },
  name: {
    flex: 1,
    color: "white",
    fontSize: 42,
    lineHeight: 47,
    fontWeight: "800",
    letterSpacing: -1.7,
  },
  intent: { fontSize: 15, color: "white", fontWeight: "600" },
  bio: { fontSize: 16, lineHeight: 23, color: "#FAFAFA" },
  tagText: {
    color: "white",
    fontSize: 14,
    lineHeight: 20,
    fontWeight: "600",
    marginTop: 4,
  },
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
    right: 14,
    top: 34,
    alignItems: "center",
    gap: 12,
  },
  compactActions: { gap: 4, top: 22 },
  shortActions: {
    flexWrap: "wrap-reverse",
    height: 150,
    width: 108,
    alignContent: "flex-start",
  },
  action: {
    borderRadius: 40,
    alignItems: "center",
    justifyContent: "center",
  },
});
