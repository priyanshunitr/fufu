import { PropsWithChildren } from "react";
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
}: PropsWithChildren<{
  title: string;
  subtitle?: string;
  onRefresh?: () => void;
  refreshing?: boolean;
}>) {
  return (
    <SafeAreaView style={s.safe} edges={["top", "left", "right"]}>
      <ScrollView
        refreshControl={
          onRefresh ? (
            <RefreshControl refreshing={refreshing} onRefresh={onRefresh} />
          ) : undefined
        }
        keyboardShouldPersistTaps="handled"
        contentContainerStyle={s.container}
      >
        <View style={s.brand}>
          <Text style={s.logo}>
            fufu<Text style={{ color: c.coral }}>.</Text>
          </Text>
          <Text style={s.badge}>FIND YOUR PEOPLE</Text>
        </View>
        <Text accessibilityRole="header" style={s.heading}>
          {title}
        </Text>
        {!!subtitle && <Text style={s.subtitle}>{subtitle}</Text>}
        <View style={s.content}>{children}</View>
      </ScrollView>
    </SafeAreaView>
  );
}
export function Card({ children }: PropsWithChildren) {
  return <View style={s.card}>{children}</View>;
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
    padding: 24,
    paddingBottom: 40,
  },
  brand: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    marginBottom: 30,
  },
  logo: { fontSize: 34, fontWeight: "900", letterSpacing: -2, color: c.ink },
  badge: { fontSize: 9, letterSpacing: 1.6, color: c.muted, fontWeight: "700" },
  heading: { color: c.ink, fontSize: 32, fontWeight: "800", letterSpacing: -1 },
  subtitle: { color: c.muted, fontSize: 15, lineHeight: 23, marginTop: 10 },
  content: { gap: 16, marginTop: 24 },
  card: {
    backgroundColor: c.card,
    borderRadius: 20,
    padding: 20,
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
    borderRadius: 12,
    backgroundColor: c.primary,
    alignItems: "center",
    justifyContent: "center",
    padding: 14,
  },
  secondary: { backgroundColor: c.soft },
  buttonText: { color: "#fff", fontWeight: "700", fontSize: 14 },
  notice: { fontSize: 13, lineHeight: 20, color: c.muted },
  row: {
    flexDirection: "row",
    alignItems: "center",
    flexWrap: "wrap",
    gap: 10,
  },
});
