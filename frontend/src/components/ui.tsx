import { ComponentProps, PropsWithChildren, ReactNode, useState } from "react";
import { Ionicons } from "@react-native-vector-icons/ionicons/static";
import { router } from "../navigation";
import {
  ActivityIndicator,
  Pressable,
  RefreshControl,
  KeyboardAvoidingView,
  Platform,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  TextInputProps,
  View,
} from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { colors as c, type } from "../theme";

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
      <KeyboardAvoidingView style={{ flex: 1 }} behavior={Platform.OS === "ios" ? "padding" : undefined}>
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
      </KeyboardAvoidingView>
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
      android_ripple={{ color: c.primary + "1F" }}
      style={({ pressed }) => ({
        width: 48,
        height: 48,
        borderRadius: 24,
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
      <Ionicons name="flame" size={24} color={light ? "white" : c.primary} />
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
          icon="arrow-back"
          label="Go back"
          onPress={
            onBack ??
            (() =>
              router.canGoBack() ? router.back() : router.replace("/discover"))
          }
        />
      ) : !title ? (
        <View style={{ flex: 1 }}><Brand /></View>
      ) : null}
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
          <View style={{ width: 48 }} />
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
      android_ripple={{ color: c.primary + "1F" }}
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
  title, onPress, busy, secondary = false, disabled = false, variant,
}: {
  title: string;
  onPress: () => void;
  busy?: boolean;
  secondary?: boolean;
  disabled?: boolean;
  variant?: "filled" | "outlined" | "tonal" | "text";
}) {
  const kind = variant ?? (secondary ? "outlined" : "filled");
  const foreground = kind === "filled" ? c.onPrimary : kind === "tonal" ? c.onSecondaryContainer : c.primary;
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityState={{ disabled: disabled || busy, busy }}
      disabled={disabled || busy}
      onPress={onPress}
      android_ripple={{ color: foreground + "1F" }}
      style={({ pressed }) => [
        s.button,
        kind === "outlined" && s.secondary,
        kind === "tonal" && { backgroundColor: c.secondaryContainer },
        kind === "text" && { backgroundColor: "transparent" },
        pressed && { opacity: 0.8 },
        (disabled || busy) && { opacity: 0.45 },
      ]}
    >
      {busy ? <ActivityIndicator color={foreground} /> : (
        <Text style={[s.buttonText, { color: foreground }]}>{title}</Text>
      )}
    </Pressable>
  );
}

export function ChoiceChip({ label, selected, onPress, disabled = false, multiple = false }: {
  label: string;
  selected: boolean;
  onPress: () => void;
  disabled?: boolean;
  multiple?: boolean;
}) {
  return (
    <Pressable
      accessibilityRole={multiple ? "checkbox" : "radio"}
      accessibilityState={{ checked: selected, disabled }}
      accessibilityLabel={label}
      disabled={disabled}
      onPress={onPress}
      style={({ pressed }) => ({ minHeight: 48, justifyContent: "center", opacity: disabled ? 0.4 : pressed ? 0.7 : 1 })}
    >
      <View style={[s.chip, selected && s.selectedChip]}>
        {selected && <Ionicons name="checkmark" size={18} color={c.onSecondaryContainer} />}
        <Text style={[type.label, { color: selected ? c.onSecondaryContainer : c.muted }]}>{label}</Text>
      </View>
    </Pressable>
  );
}

export function Field({ label, helper, onFocus, onBlur, style, ...props }: TextInputProps & { label: string; helper?: string }) {
  const [focused, setFocused] = useState(false);
  return (
    <View style={{ gap: 4 }}>
      <Text style={[s.label, { color: focused ? c.primary : c.muted }]}>{label}</Text>
      <TextInput
        {...props}
        accessibilityLabel={label}
        placeholderTextColor={c.outline}
        selectionColor={c.primary}
        onFocus={(event) => { setFocused(true); onFocus?.(event); }}
        onBlur={(event) => { setFocused(false); onBlur?.(event); }}
        style={[
          s.input,
          props.multiline && { minHeight: 104, textAlignVertical: "top" },
          focused && { borderColor: c.primary, backgroundColor: c.card },
          props.editable === false && { opacity: 0.6 },
          style,
        ]}
      />
      {!!helper && <Text style={s.notice}>{helper}</Text>}
    </View>
  );
}

export function SetupProgress({ step }: { step: 1 | 2 }) {
  return (
    <View style={{ gap: 8 }}>
      <Text style={s.notice}>Step {step} of 2</Text>
      <View accessibilityRole="progressbar" accessibilityValue={{ min: 0, max: 2, now: step }} style={{ height: 4, borderRadius: 2, backgroundColor: c.secondaryContainer }}>
        <View style={{ height: 4, borderRadius: 2, width: step === 1 ? "50%" : "100%", backgroundColor: c.primary }} />
      </View>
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
  container: { width: "100%", maxWidth: 640, alignSelf: "center", padding: 16, paddingBottom: 32 },
  brand: { flexDirection: "row", alignItems: "center", justifyContent: "space-between", marginBottom: 24 },
  logo: { fontSize: 24, fontWeight: "600", letterSpacing: -0.5, color: c.primary },
  appHeader: { minHeight: 64, paddingHorizontal: 16, flexDirection: "row", alignItems: "center", gap: 8, backgroundColor: c.background },
  headerTitle: { flex: 1, ...type.title, color: c.ink, textAlign: "left" },
  menuRow: { minHeight: 64, paddingHorizontal: 16, paddingVertical: 12, flexDirection: "row", alignItems: "center", gap: 16 },
  badge: { fontSize: 12, color: c.muted, fontWeight: "500" },
  heading: { color: c.ink, ...type.headline },
  subtitle: { color: c.muted, ...type.body, marginBottom: 16 },
  content: { gap: 16 },
  card: { backgroundColor: c.card, borderRadius: 12, padding: 16, borderWidth: 1, borderColor: c.line, gap: 16 },
  body: { ...type.body, color: c.ink },
  label: { ...type.label, color: c.ink },
  input: { minHeight: 56, borderColor: c.outline, borderWidth: 1, borderRadius: 4, paddingHorizontal: 16, paddingVertical: 14, fontSize: 16, color: c.ink, backgroundColor: c.background },
  button: { minHeight: 48, borderRadius: 24, overflow: "hidden", backgroundColor: c.primary, alignItems: "center", justifyContent: "center", paddingHorizontal: 24, paddingVertical: 12 },
  secondary: { backgroundColor: "transparent", borderWidth: 1, borderColor: c.outline },
  buttonText: { color: c.onPrimary, ...type.label, textAlign: "center" },
  chip: { minHeight: 32, borderRadius: 8, borderWidth: 1, borderColor: c.outline, paddingHorizontal: 12, paddingVertical: 6, flexDirection: "row", alignItems: "center", gap: 8 },
  selectedChip: { backgroundColor: c.secondaryContainer, borderColor: c.secondaryContainer },
  notice: { fontSize: 12, lineHeight: 18, color: c.muted },
  row: { flexDirection: "row", alignItems: "center", flexWrap: "wrap", gap: 8 },
});
