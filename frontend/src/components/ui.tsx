import { ComponentProps, PropsWithChildren, ReactNode } from "react";
import { Ionicons } from "@expo/vector-icons";
import { router } from "expo-router";
import { LinearGradient } from "expo-linear-gradient";
import {
  ActivityIndicator,
  Pressable,
  RefreshControl,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  TextInputProps,
  View,
} from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { colors as c } from "../theme";

export function Screen({
  children,
  title,
  subtitle,
  onRefresh,
  refreshing = false,
  header,
}: PropsWithChildren<{
  title: string;
  subtitle?: string;
  onRefresh?: () => void;
  refreshing?: boolean;
  header?: ReactNode;
}>) {
  return (
    <SafeAreaView style={s.safe} edges={["top", "left", "right"]}>
      {header ?? <AppHeader title={title} back />}
      <ScrollView
        refreshControl={
          onRefresh ? (
            <RefreshControl refreshing={refreshing} onRefresh={onRefresh} />
          ) : undefined
        }
        keyboardShouldPersistTaps="handled"
        contentContainerStyle={s.container}
      >
        {!!subtitle && <Text style={s.subtitle}>{subtitle}</Text>}
        <View style={s.content}>{children}</View>
      </ScrollView>
    </SafeAreaView>
  );
}
export function Card({ children }: PropsWithChildren) {
  return <View style={s.card}>{children}</View>;
}
export type IconName = ComponentProps<typeof Ionicons>["name"];
export function IconButton({
  icon,
  label,
  onPress,
  color = c.muted,
  size = 25,
  disabled = false,
}: {
  icon: IconName;
  label: string;
  onPress: () => void;
  color?: string;
  size?: number;
  disabled?: boolean;
}) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      accessibilityState={{ disabled }}
      disabled={disabled}
      onPress={onPress}
      style={({ pressed }) => ({
        width: 44,
        height: 44,
        alignItems: "center",
        justifyContent: "center",
        opacity: pressed || disabled ? 0.45 : 1,
      })}
    >
      <Ionicons name={icon} size={size} color={color} />
    </Pressable>
  );
}
export function Brand({ light = false }: { light?: boolean }) {
  return (
    <View style={{ flexDirection: "row", alignItems: "center", gap: 3 }}>
      <Ionicons name="flame" size={32} color={light ? "white" : c.primary} />
      <Text style={[s.logo, light && { color: "white" }]}>fufu</Text>
    </View>
  );
}
export function AppHeader({
  title,
  back = false,
  right,
  onBack,
}: {
  title?: string;
  back?: boolean;
  right?: ReactNode;
  onBack?: () => void;
}) {
  return (
    <View style={s.appHeader}>
      {back ? (
        <IconButton
          icon="chevron-back"
          label="Go back"
          onPress={
            onBack ??
            (() =>
              router.canGoBack() ? router.back() : router.replace("/discover"))
          }
        />
      ) : (
        <Brand />
      )}
      {title && (
        <Text
          accessibilityRole="header"
          numberOfLines={1}
          style={s.headerTitle}
        >
          {title}
        </Text>
      )}
      {right ??
        (back ? (
          <View style={{ width: 44 }} />
        ) : (
          <IconButton
            icon="notifications-outline"
            label="Notifications"
            onPress={() => router.push("/notifications")}
          />
        ))}
    </View>
  );
}
export function MenuRow({
  icon,
  title,
  detail,
  onPress,
  danger = false,
}: {
  icon: IconName;
  title: string;
  detail?: string;
  onPress: () => void;
  danger?: boolean;
}) {
  return (
    <Pressable
      accessibilityRole="button"
      onPress={onPress}
      style={({ pressed }) => [
        s.menuRow,
        pressed && { backgroundColor: c.soft },
      ]}
    >
      <Ionicons name={icon} size={22} color={danger ? c.danger : c.muted} />
      <View style={{ flex: 1, gap: 3 }}>
        <Text style={{ fontSize: 16, color: danger ? c.danger : c.ink }}>
          {title}
        </Text>
        {detail && <Text style={s.notice}>{detail}</Text>}
      </View>
      <Ionicons name="chevron-forward" size={18} color={c.muted} />
    </Pressable>
  );
}
export function Body({
  children,
  muted = false,
}: PropsWithChildren<{ muted?: boolean }>) {
  return <Text style={[s.body, muted && { color: c.muted }]}>{children}</Text>;
}
export function Label({ children }: PropsWithChildren) {
  return <Text style={s.label}>{children}</Text>;
}
export function Button({
  title,
  onPress,
  busy,
  secondary = false,
  disabled = false,
}: {
  title: string;
  onPress: () => void;
  busy?: boolean;
  secondary?: boolean;
  disabled?: boolean;
}) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityState={{ disabled: disabled || busy, busy }}
      disabled={disabled || busy}
      onPress={onPress}
      style={({ pressed }) => [
        s.button,
        secondary && s.secondary,
        (pressed || disabled || busy) && { opacity: 0.55 },
      ]}
    >
      {!secondary && (
        <LinearGradient
          pointerEvents="none"
          colors={[c.coral, c.primary]}
          start={{ x: 0, y: 0 }}
          end={{ x: 1, y: 1 }}
          style={StyleSheet.absoluteFill}
        />
      )}
      {busy ? (
        <ActivityIndicator color={secondary ? c.ink : "#fff"} />
      ) : (
        <Text style={[s.buttonText, secondary && { color: c.ink }]}>
          {title}
        </Text>
      )}
    </Pressable>
  );
}
export function Field({ label, ...props }: TextInputProps & { label: string }) {
  return (
    <View style={{ gap: 7 }}>
      <Label>{label}</Label>
      <TextInput
        accessibilityLabel={label}
        placeholderTextColor={c.muted}
        style={[
          s.input,
          props.multiline && { minHeight: 100, textAlignVertical: "top" },
        ]}
        {...props}
      />
    </View>
  );
}
export function Notice({
  text,
  error = false,
}: {
  text?: string;
  error?: boolean;
}) {
  return text ? (
    <Text
      accessibilityLiveRegion="polite"
      style={[s.notice, error && { color: c.danger }]}
    >
      {text}
    </Text>
  ) : null;
}
export function Loading() {
  return <ActivityIndicator style={{ padding: 30 }} color={c.primary} />;
}
export const s = StyleSheet.create({
  safe: { flex: 1, backgroundColor: c.background },
  container: {
    width: "100%",
    maxWidth: 640,
    alignSelf: "center",
    padding: 20,
    paddingBottom: 40,
  },
  brand: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    marginBottom: 30,
  },
  logo: {
    fontSize: 32,
    fontWeight: "800",
    letterSpacing: -1.8,
    color: c.primary,
  },
  appHeader: {
    minHeight: 60,
    paddingHorizontal: 14,
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    gap: 8,
    backgroundColor: c.card,
    borderBottomColor: c.line,
    borderBottomWidth: StyleSheet.hairlineWidth,
  },
  headerTitle: {
    flex: 1,
    fontSize: 18,
    fontWeight: "700",
    color: c.ink,
    textAlign: "center",
  },
  menuRow: {
    minHeight: 58,
    paddingHorizontal: 16,
    paddingVertical: 13,
    flexDirection: "row",
    alignItems: "center",
    gap: 14,
    borderBottomWidth: StyleSheet.hairlineWidth,
    borderBottomColor: c.line,
  },
  badge: { fontSize: 9, letterSpacing: 1.6, color: c.muted, fontWeight: "700" },
  heading: { color: c.ink, fontSize: 32, fontWeight: "800", letterSpacing: -1 },
  subtitle: { color: c.muted, fontSize: 15, lineHeight: 22, marginBottom: 16 },
  content: { gap: 16 },
  card: {
    backgroundColor: c.card,
    borderRadius: 16,
    padding: 18,
    borderWidth: 1,
    borderColor: c.line,
    gap: 12,
  },
  body: { fontSize: 15, lineHeight: 23, color: c.ink },
  label: { fontSize: 13, color: c.ink, fontWeight: "700" },
  input: {
    borderColor: c.line,
    borderWidth: 1,
    borderRadius: 12,
    padding: 14,
    fontSize: 16,
    color: c.ink,
    backgroundColor: c.card,
  },
  button: {
    minHeight: 48,
    borderRadius: 28,
    overflow: "hidden",
    backgroundColor: c.primary,
    alignItems: "center",
    justifyContent: "center",
    padding: 14,
  },
  secondary: { backgroundColor: c.soft, borderWidth: 1, borderColor: c.line },
  buttonText: { color: "#fff", fontWeight: "700", fontSize: 15 },
  notice: { fontSize: 13, lineHeight: 20, color: c.muted },
  row: {
    flexDirection: "row",
    alignItems: "center",
    flexWrap: "wrap",
    gap: 10,
  },
});
