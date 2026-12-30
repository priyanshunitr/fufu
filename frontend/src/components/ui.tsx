import { ComponentProps, PropsWithChildren, ReactNode, useState } from "react";
import { Ionicons } from "@react-native-vector-icons/ionicons/static";
import { router } from "../navigation";
import {
  ActivityIndicator,
  useWindowDimensions,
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
      <KeyboardAvoidingView
        style={{ flex: 1 }}
        behavior={Platform.OS === "ios" ? "padding" : undefined}
      >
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
export function SectionTabs({
  labels,
  selected,
  select,
}: {
  labels: readonly string[];
  selected: number;
  select: (index: number) => void;
}) {
  return (
    <View accessibilityRole="tablist" style={s.tabs}>
      {labels.map((label, index) => {
        const active = index === selected;
        return (
          <Pressable
            key={label}
            accessibilityRole="tab"
            accessibilityState={{ selected: active }}
            aria-selected={active}
            style={[s.tab, active && { borderBottomColor: c.orange }]}
            onPress={() => select(index)}
          >
            <Text
              style={[
                type.label,
                {
                  color: active ? c.ink : c.muted,
                  fontWeight: active ? "700" : "500",
                },
              ]}
            >
              {label}
            </Text>
          </Pressable>
        );
      })}
    </View>
  );
}

export function EmptyState({
  icon,
  title,
  detail,
  children,
}: PropsWithChildren<{ icon: IconName; title: string; detail: string }>) {
  return (
    <View style={s.empty}>
      <Ionicons name={icon} size={38} color={c.ember} />
      <Text
        accessibilityRole="header"
        style={[type.title, { textAlign: "center", color: c.ink }]}
      >
        {title}
      </Text>
      <Text
        style={[
          type.body,
          { textAlign: "center", color: c.muted, marginBottom: 8 },
        ]}
      >
        {detail}
      </Text>
      {children}
    </View>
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
  color = c.ink,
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
      <Ionicons name="flame" size={28} color={c.orange} />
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
  const { height } = useWindowDimensions();
  return (
    <View
      style={[
        s.appHeader,
        height < 500 && { minHeight: 56 },
        back && { minHeight: 62, paddingHorizontal: 6 },
      ]}
    >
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
        <View style={{ flex: 1 }}>
          <Brand />
        </View>
      ) : null}
      {title && (
        <Text
          accessibilityRole="header"
          numberOfLines={1}
          style={[s.headerTitle, !back && type.headline]}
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
      accessibilityLabel={detail ? `${title}, ${detail}` : title}
      onPress={onPress}
      android_ripple={{ color: c.primary + "1F" }}
      style={({ pressed }) => [
        s.menuRow,
        pressed && { backgroundColor: c.soft },
      ]}
    >
      <Ionicons name={icon} size={22} color={danger ? c.danger : c.ink} />
      <View style={{ flex: 1, gap: 3 }}>
        <Text
          style={{
            fontSize: 16,
            fontWeight: "600",
            letterSpacing: -0.25,
            color: danger ? c.danger : c.ink,
          }}
        >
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
  variant,
}: {
  title: string;
  onPress: () => void;
  busy?: boolean;
  secondary?: boolean;
  disabled?: boolean;
  variant?: "accent" | "filled" | "outlined" | "tonal" | "text";
}) {
  const kind = variant ?? (secondary ? "outlined" : "filled");
  const foreground =
    kind === "accent"
      ? c.ink
      : kind === "filled"
        ? c.onPrimary
        : kind === "tonal"
          ? c.onSecondaryContainer
          : c.primary;
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityState={{ disabled: disabled || busy, busy }}
      disabled={disabled || busy}
      onPress={onPress}
      android_ripple={{ color: foreground + "1F" }}
      style={({ pressed }) => [
        s.button,
        kind === "accent" && { backgroundColor: c.orange },
        kind === "outlined" && s.secondary,
        kind === "tonal" && { backgroundColor: c.secondaryContainer },
        kind === "text" && { backgroundColor: "transparent" },
        pressed && { opacity: 0.8 },
        (disabled || busy) && { opacity: 0.45 },
      ]}
    >
      {busy ? (
        <ActivityIndicator color={foreground} />
      ) : (
        <Text style={[s.buttonText, { color: foreground }]}>{title}</Text>
      )}
    </Pressable>
  );
}

export function ChoiceChip({
  label,
  selected,
  onPress,
  disabled = false,
  multiple = false,
}: {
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
      style={({ pressed }) => ({
        minHeight: 48,
        justifyContent: "center",
        opacity: disabled ? 0.4 : pressed ? 0.7 : 1,
      })}
    >
      <View style={[s.chip, selected && s.selectedChip]}>
        {selected && (
          <Ionicons name="checkmark" size={18} color={c.onSecondaryContainer} />
        )}
        <Text
          style={[
            type.label,
            { color: selected ? c.onSecondaryContainer : c.muted },
          ]}
        >
          {label}
        </Text>
      </View>
    </Pressable>
  );
}

export function Field({
  label,
  helper,
  onFocus,
  onBlur,
  style,
  ...props
}: TextInputProps & { label: string; helper?: string }) {
  const [focused, setFocused] = useState(false);
  return (
    <View style={{ gap: 4 }}>
      <Text style={[s.label, { color: focused ? c.primary : c.muted }]}>
        {label}
      </Text>
      <TextInput
        {...props}
        accessibilityLabel={label}
        placeholderTextColor={c.outline}
        selectionColor={c.primary}
        onFocus={(event) => {
          setFocused(true);
          onFocus?.(event);
        }}
        onBlur={(event) => {
          setFocused(false);
          onBlur?.(event);
        }}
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
      <View
        accessibilityRole="progressbar"
        accessibilityValue={{ min: 0, max: 2, now: step }}
        style={{
          height: 4,
          borderRadius: 2,
          backgroundColor: c.secondaryContainer,
        }}
      >
        <View
          style={{
            height: 4,
            borderRadius: 2,
            width: step === 1 ? "50%" : "100%",
            backgroundColor: c.primary,
          }}
        />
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
      accessibilityRole={error ? "alert" : undefined}
      style={[
        s.notice,
        s.feedback,
        error && { color: c.danger, backgroundColor: "#FFF1EC" },
      ]}
    >
      {text}
    </Text>
  ) : null;
}
export function Loading() {
  return (
    <View
      accessibilityRole="progressbar"
      accessibilityLabel="Loading"
      style={{ alignItems: "center", gap: 12, padding: 28 }}
    >
      <ActivityIndicator color={c.ember} />
      <Text style={s.notice}>Loading…</Text>
    </View>
  );
}
export const s = StyleSheet.create({
  empty: {
    alignSelf: "center",
    width: "100%",
    maxWidth: 400,
    alignItems: "center",
    gap: 12,
    paddingHorizontal: 12,
    paddingVertical: 48,
  },
  tabs: {
    flexDirection: "row",
    gap: 20,
    borderBottomColor: c.line,
    borderBottomWidth: 1,
  },
  tab: {
    flexShrink: 1,
    minHeight: 48,
    justifyContent: "center",
    alignItems: "center",
    minWidth: 48,
    paddingHorizontal: 3,
    borderBottomWidth: 3,
    borderBottomColor: "transparent",
  },
  safe: { flex: 1, backgroundColor: c.background },
  container: {
    width: "100%",
    maxWidth: 808,
    alignSelf: "center",
    padding: 20,
    paddingTop: 8,
    paddingBottom: 40,
  },
  brand: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    marginBottom: 24,
  },
  logo: {
    fontSize: 32,
    fontWeight: "900",
    letterSpacing: -2,
    color: c.primary,
  },
  appHeader: {
    width: "100%",
    alignSelf: "center",
    maxWidth: 808,
    minHeight: 78,
    paddingLeft: 20,
    paddingRight: 10,
    flexDirection: "row",
    alignItems: "center",
    gap: 8,
    backgroundColor: c.background,
  },
  headerTitle: { flex: 1, ...type.title, color: c.ink, textAlign: "left" },
  menuRow: {
    minHeight: 60,
    paddingHorizontal: 2,
    paddingVertical: 12,
    borderBottomWidth: StyleSheet.hairlineWidth,
    borderBottomColor: c.line,
    flexDirection: "row",
    alignItems: "center",
    gap: 16,
  },
  badge: { fontSize: 12, color: c.muted, fontWeight: "500" },
  heading: { color: c.ink, ...type.headline },
  subtitle: { color: c.muted, ...type.body, marginBottom: 16 },
  content: { gap: 16 },
  card: {
    backgroundColor: c.card,
    borderRadius: 12,
    padding: 16,
    borderWidth: 1,
    borderColor: c.line,
    gap: 16,
  },
  body: { ...type.body, color: c.ink },
  label: { ...type.label, color: c.ink },
  input: {
    minHeight: 56,
    borderColor: c.outline,
    borderWidth: 1,
    borderRadius: 12,
    paddingHorizontal: 16,
    paddingVertical: 14,
    fontSize: 16,
    color: c.ink,
    backgroundColor: c.background,
  },
  button: {
    minHeight: 48,
    borderRadius: 12,
    overflow: "hidden",
    backgroundColor: c.primary,
    alignItems: "center",
    justifyContent: "center",
    paddingHorizontal: 10,
    paddingVertical: 12,
  },
  secondary: {
    backgroundColor: "transparent",
    borderWidth: 1,
    borderColor: c.outline,
  },
  buttonText: { color: c.onPrimary, ...type.label, textAlign: "center" },
  chip: {
    minHeight: 44,
    borderRadius: 10,
    borderWidth: 1,
    borderColor: c.outline,
    paddingHorizontal: 12,
    paddingVertical: 6,
    flexDirection: "row",
    alignItems: "center",
    gap: 8,
  },
  selectedChip: {
    backgroundColor: c.secondaryContainer,
    borderColor: c.secondaryContainer,
  },
  notice: { fontSize: 14, lineHeight: 20, color: c.muted },
  feedback: {
    padding: 12,
    borderRadius: 10,
    backgroundColor: c.soft,
    color: c.ink,
  },
  row: { flexDirection: "row", alignItems: "center", flexWrap: "wrap", gap: 8 },
});
