import { useState } from "react";
import { Redirect, router } from "expo-router";
import { Switch, View } from "react-native";
import {
  Screen,
  Card,
  Body,
  Button,
  Field,
  Notice,
  Loading,
  s,
} from "../components/ui";
import { api, message } from "../lib/api";
import { useAuth } from "../features/auth/AuthProvider";
export default function Onboarding() {
  const { user, loading, refresh } = useAuth();
  const [name, setName] = useState("");
  const [birthday, setBirthday] = useState("");
  const [accept, setAccept] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  if (loading) return <Loading />;
  if (!user) return <Redirect href="/sign-in" />;
  if (user.onboarded) return <Redirect href="/(tabs)/communities" />;
  async function save() {
    setBusy(true);
    setError("");
    try {
      await api("/me/onboarding", {
        method: "POST",
        body: {
          display_name: name,
          birth_date: birthday,
          accept_rules: accept,
        },
      });
      await refresh();
      router.replace("/(tabs)/communities");
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <Screen
      title="Make yourself at home."
      subtitle="A couple of details before your first conversation."
    >
      <Card>
        <Field
          label="Display name"
          value={name}
          onChangeText={setName}
          maxLength={50}
          autoComplete="name"
        />
        <Field
          label="Birthday (YYYY-MM-DD)"
          placeholder="2000-01-31"
          value={birthday}
          onChangeText={setBirthday}
          maxLength={10}
        />
        <Body muted>
          You must be at least 18. Your full birthday stays private and cannot
          be changed here after onboarding.
        </Body>
        <View style={s.row}>
          <Switch
            accessibilityLabel="Accept community rules and confirm I am 18 or older"
            value={accept}
            onValueChange={setAccept}
          />
          <View style={{ flex: 1 }}>
            <Body>I am 18 or older and accept the community rules.</Body>
          </View>
        </View>
        <Button
          title="Read the rules"
          secondary
          onPress={() => router.push("/rules")}
        />
        <Notice text={error} error />
        <Button
          title="Find my communities"
          busy={busy}
          disabled={!accept}
          onPress={save}
        />
      </Card>
      <Body muted>
        Your community profile is separate from dating. You can decide whether
        to enable dating later.
      </Body>
    </Screen>
  );
}
