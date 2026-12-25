import { useState } from "react";
import { Redirect, router } from "../navigation";
import {
  KeyboardAvoidingView,
  Platform,
  ScrollView,
  StyleSheet,
  Text,
  View,
} from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { Brand, Button, Field, IconButton, Notice } from "../components/ui";
import { api, message } from "../lib/api";
import { useResource } from "../lib/useResource";
import { AuthOptions, useAuth } from "../features/auth/AuthProvider";
import { colors as c } from "../theme";
export default function SignIn() {
  const { user, signIn, signInWithPassword, error: connectionError } = useAuth();
  const options = useResource<AuthOptions>("/auth/options");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [visible, setVisible] = useState(false);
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
    if (needsPassword && register && Array.from(password).length < 6) {
      setError("Use at least 6 characters for your password.");
      return;
    }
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
    <View style={{ flex: 1, backgroundColor: c.background }}>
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
              <Brand />
              <Text style={styles.headline}>{register ? "Meet someone new." : "Welcome back."}</Text>
              <Text style={styles.tagline}>People, conversations, and things in common.</Text>
            </View>
            <View style={styles.form}>
              <Text style={styles.formTitle}>
                {needsPassword ? (register ? "Create your account" : "Sign in") : sent ? "Check your inbox" : "Let's get started"}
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
                <View>
                  <Field
                    key={register ? "new-password" : "current-password"}
                    label="Password"
                    placeholder={register ? "At least 6 characters" : "Your password"}
                    secureTextEntry={!visible}
                    style={{ paddingRight: 56 }}
                    autoCapitalize="none"
                    autoCorrect={false}
                    autoComplete={register ? "new-password" : "current-password"}
                    value={password}
                    onChangeText={setPassword}
                    editable={!busy}
                    onSubmitEditing={submit}
                  />
                  <View style={{ position: "absolute", right: 4, bottom: 4 }}>
                    <IconButton
                      label={visible ? "Hide password" : "Show password"}
                      icon={visible ? "eye-off-outline" : "eye-outline"}
                      size={22}
                      disabled={busy}
                      onPress={() => setVisible(!visible)}
                    />
                  </View>
                </View>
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
                    variant="text"
                    disabled={busy}
                    onPress={() => {
                      setRegister(!register);
                      setPassword("");
                      setVisible(false);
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
                  variant="text"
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
    </View>
  );
}
const styles = StyleSheet.create({
  page: { flexGrow: 1, padding: 24, justifyContent: "center", maxWidth: 480, width: "100%", alignSelf: "center", gap: 32 },
  hero: { alignItems: "flex-start", gap: 16, paddingTop: 24 },
  headline: { fontSize: 32, lineHeight: 40, color: c.ink, fontWeight: "400" },
  tagline: { color: c.muted, fontSize: 16, lineHeight: 24 },
  form: { gap: 20 },
  formTitle: { color: c.ink, fontSize: 22, lineHeight: 28, fontWeight: "400" },
  copy: { color: c.muted, lineHeight: 20, fontSize: 14 },
  legal: { fontSize: 12, lineHeight: 18, color: c.muted, textAlign: "center" },
  links: { flexDirection: "row", flexWrap: "wrap", justifyContent: "center", gap: 16 },
  link: { fontSize: 14, color: c.primary, minHeight: 48, paddingVertical: 14 },
});
