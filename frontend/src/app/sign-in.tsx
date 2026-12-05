import { useState } from "react";
import { Redirect, router } from "expo-router";
import {
  KeyboardAvoidingView,
  Platform,
  ScrollView,
  StyleSheet,
  Text,
  View,
} from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { LinearGradient } from "expo-linear-gradient";
import { Ionicons } from "@expo/vector-icons";
import { Brand, Button, Field, Notice } from "../components/ui";
import { api, message } from "../lib/api";
import { useResource } from "../lib/useResource";
import { AuthOptions, useAuth } from "../features/auth/AuthProvider";
import { colors as c } from "../theme";
export default function SignIn() {
  const { user, signIn, signInWithPassword, error: connectionError } = useAuth();
  const options = useResource<AuthOptions>("/auth/options");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [register, setRegister] = useState(false);
  const [code, setCode] = useState("");
  const [sent, setSent] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const needsCode = options.data?.email_code_required ?? true;
  const needsPassword = options.data?.mode === "password";
  if (user)
    return (
      <Redirect href={user.onboarded ? "/(tabs)/discover" : "/onboarding"} />
    );
  async function submit() {
    if (busy || !options.data) return;
    setBusy(true);
    setError("");
    try {
      if (needsPassword) {
        await signInWithPassword(email.trim(), password, register);
        setPassword("");
        router.replace("/");
      } else if (needsCode && !sent) {
        await api("/auth/request-code", {
          method: "POST",
          body: { email: email.trim() },
        });
        setSent(true);
      } else {
        await signIn(email.trim(), needsCode ? code.trim() : undefined);
        router.replace("/");
      }
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <LinearGradient
      colors={[c.coral, c.primary]}
      start={{ x: 0, y: 0 }}
      end={{ x: 0.8, y: 1 }}
      style={{ flex: 1 }}
    >
      <SafeAreaView style={{ flex: 1 }}>
        <KeyboardAvoidingView
          style={{ flex: 1 }}
          behavior={Platform.OS === "ios" ? "padding" : "height"}
        >
          <ScrollView
            keyboardShouldPersistTaps="handled"
            contentContainerStyle={styles.page}
          >
            <View style={styles.hero}>
              <Brand light />
              <Ionicons name="flame" color="white" size={80} />
              <Text style={styles.headline}>
                A spark starts{"\n"}with a hello.
              </Text>
              <Text style={styles.tagline}>
                Meet people. Find your kind of connection.
              </Text>
            </View>
            <View style={styles.form}>
              <Text style={styles.formTitle}>
                {needsPassword ? (register ? "Create your account" : "Welcome back") : sent ? "Check your inbox" : "Let's get started"}
              </Text>
              <Text style={styles.copy}>
                {needsPassword
                  ? register ? "Just an email and a password to get started." : "Sign in to find your next connection."
                  : sent
                  ? "Enter the six-digit code we sent you."
                  : "New here or coming back? Start with your email."}
              </Text>
              <Field
                label="Email address"
                placeholder="you@example.com"
                autoCapitalize="none"
                autoCorrect={false}
                keyboardType="email-address"
                autoComplete="email"
                value={email}
                onChangeText={setEmail}
                editable={!sent && !busy}
              />
              {needsPassword && (
                <Field
                  key={register ? "new-password" : "current-password"}
                  label="Password"
                  placeholder={register ? "At least 12 characters" : "Your password"}
                  secureTextEntry
                  autoCapitalize="none"
                  autoCorrect={false}
                  autoComplete={register ? "new-password" : "current-password"}
                  value={password}
                  onChangeText={setPassword}
                  editable={!busy}
                  onSubmitEditing={submit}
                />
              )}
              {sent && (
                <Field
                  label="Six-digit email code"
                  keyboardType="number-pad"
                  autoComplete="one-time-code"
                  maxLength={6}
                  value={code}
                  onChangeText={setCode}
                />
              )}
              <Notice text={error || connectionError || options.error} error />
              {options.error ? (
                <Button title="Reconnect" onPress={options.refresh} />
              ) : (
                <Button
                  title={needsPassword ? (register ? "Create account" : "Sign in") : sent ? "Verify and continue" : "Continue"}
                  busy={busy || options.loading}
                  disabled={!email.trim() || (needsPassword && !password) || (sent && code.length !== 6)}
                  onPress={submit}
                />
              )}
              {needsPassword && (
                <>
                  <Button
                    title={register ? "Already have an account? Sign in" : "New here? Create an account"}
                    secondary
                    disabled={busy}
                    onPress={() => {
                      setRegister(!register);
                      setPassword("");
                      setError("");
                    }}
                  />
                  {!register && (
                    <Text accessibilityRole="link" style={[styles.link, { textAlign: "center" }]} onPress={() => router.push("/support")}>
                      Trouble signing in? Get help
                    </Text>
                  )}
                </>
              )}
              {sent && (
                <Button
                  title="Change email"
                  secondary
                  disabled={busy}
                  onPress={() => {
                    setSent(false);
                    setCode("");
                    setError("");
                  }}
                />
              )}
              <Text style={styles.legal}>
                For people 18 and over. Your email stays private.
              </Text>
              <View style={styles.links}>
                <Text
                  accessibilityRole="link"
                  onPress={() => router.push("/rules")}
                  style={styles.link}
                >
                  Community rules
                </Text>
                <Text
                  accessibilityRole="link"
                  onPress={() => router.push("/privacy")}
                  style={styles.link}
                >
                  Privacy
                </Text>
                <Text
                  accessibilityRole="link"
                  onPress={() => router.push("/support")}
                  style={styles.link}
                >
                  Help
                </Text>
              </View>
            </View>
          </ScrollView>
        </KeyboardAvoidingView>
      </SafeAreaView>
    </LinearGradient>
  );
}
const styles = StyleSheet.create({
  page: {
    flexGrow: 1,
    padding: 24,
    justifyContent: "center",
    maxWidth: 520,
    width: "100%",
    alignSelf: "center",
    gap: 30,
  },
  hero: { alignItems: "center", gap: 18, paddingTop: 16 },
  headline: {
    fontSize: 39,
    lineHeight: 43,
    color: "white",
    fontWeight: "800",
    letterSpacing: -1.4,
    textAlign: "center",
  },
  tagline: { color: "white", fontSize: 15, textAlign: "center" },
  form: { backgroundColor: "white", borderRadius: 24, padding: 23, gap: 18 },
  formTitle: { color: c.ink, fontSize: 24, fontWeight: "700" },
  copy: { color: c.muted, lineHeight: 21, fontSize: 14, marginTop: -8 },
  legal: { fontSize: 12, lineHeight: 18, color: c.muted, textAlign: "center" },
  links: { flexDirection: "row", justifyContent: "center", gap: 18 },
  link: {
    fontSize: 12,
    color: c.muted,
    textDecorationLine: "underline",
    paddingVertical: 5,
  },
});
