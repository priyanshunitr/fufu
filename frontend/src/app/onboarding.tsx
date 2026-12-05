import { useState } from "react";
import { Redirect, router } from "expo-router";
import { Text, View } from "react-native";
import {
  AppHeader,
  Screen,
  Button,
  Field,
  Notice,
  Loading,
} from "../components/ui";
import { api, message } from "../lib/api";
import { useAuth } from "../features/auth/AuthProvider";
import { colors as c } from "../theme";
export default function Onboarding() {
  const { user, loading, refresh, signOut } = useAuth();
  const [name, setName] = useState("");
  const [birthday, setBirthday] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  if (loading) return <Loading />;
  if (!user) return <Redirect href="/sign-in" />;
  if (user.onboarded) return <Redirect href="/onboarding-dating" />;
  async function changeEmail() {
    if (busy) return;
    setBusy(true);
    try {
      await signOut();
      router.replace("/sign-in");
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  async function save() {
    setBusy(true);
    setError("");
    try {
      await api("/me/onboarding", {
        method: "POST",
        body: {
          display_name: name.trim(),
          birth_date: birthday,
          accept_rules: true,
        },
      });
      await refresh();
      router.replace("/onboarding-dating");
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <Screen
      title="About you"
      header={<AppHeader title="About you" back onBack={changeEmail} />}
    >
      <View style={{ gap: 25, paddingTop: 20 }}>
        <Text
          style={{
            fontSize: 34,
            lineHeight: 39,
            fontWeight: "800",
            color: c.ink,
            letterSpacing: -1,
          }}
        >
          First, the basics.
        </Text>
        <Text style={{ fontSize: 16, lineHeight: 24, color: c.muted }}>
          Step 1 of 2. Tell us what to call you and when you were born.
        </Text>
        <Field
          label="First name"
          placeholder="Your name"
          value={name}
          onChangeText={setName}
          maxLength={50}
          autoComplete="given-name"
        />
        <Field
          label="Birthday (YYYY-MM-DD)"
          placeholder="2000-01-31"
          value={birthday}
          onChangeText={(v) => {
            const digits = v.replace(/\D/g, "").slice(0, 8);
            setBirthday(
              digits.slice(0, 4) +
                (digits.length > 4 ? "-" + digits.slice(4, 6) : "") +
                (digits.length > 6 ? "-" + digits.slice(6, 8) : ""),
            );
          }}
          keyboardType="number-pad"
          maxLength={10}
        />
        <Text style={{ color: c.muted, fontSize: 13, lineHeight: 20 }}>
          You must be 18 or older. Your full birthday stays private. By
          continuing, you accept our{" "}
          <Text
            accessibilityRole="link"
            onPress={() => router.push("/rules")}
            style={{ color: c.primary }}
          >
            community rules
          </Text>
          .
        </Text>
        <Notice text={error} error />
        <Button
          title="Continue"
          busy={busy}
          disabled={name.trim().length < 2 || birthday.length !== 10}
          onPress={save}
        />
        <Text style={{ color: c.muted, fontSize: 13, textAlign: "center" }}>
          Next: add a photo, a short bio, and who you would like to meet.
        </Text>
      </View>
    </Screen>
  );
}
