import { useState } from "react";
import { Redirect, router } from "expo-router";
import { Screen, Card, Body, Button, Field, Notice } from "../components/ui";
import { api, message } from "../lib/api";
import { useAuth } from "../features/auth/AuthProvider";

export default function SignIn() {
  const { user, signIn, error: connectionError } = useAuth();
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [sent, setSent] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  if (user)
    return (
      <Redirect href={user.onboarded ? "/(tabs)/communities" : "/onboarding"} />
    );
  async function send() {
    setBusy(true);
    setError("");
    try {
      const result = await api<{ message: string }>("/auth/request-code", {
        method: "POST",
        body: { email: email.trim() },
      });
      setSent(true);
      setNotice(result.message);
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  async function verify() {
    setBusy(true);
    setError("");
    try {
      await signIn(email.trim(), code.trim());
      router.replace("/");
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <Screen
      title={"A little spark.\nA lot in common."}
      subtitle="Find your people through shared interests. Make a connection when it feels right."
    >
      <Card>
        <Body>
          Communities first. Dating on your terms. Open to everyone aged 18 and
          over.
        </Body>
        <Field
          label="Email address"
          placeholder="you@example.com"
          autoCapitalize="none"
          keyboardType="email-address"
          autoComplete="email"
          value={email}
          onChangeText={setEmail}
          editable={!sent}
        />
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
        <Notice text={error || connectionError} error />
        <Notice text={notice} />
        <Button
          title={sent ? "Verify and continue" : "Send my sign-in code"}
          onPress={sent ? verify : send}
          busy={busy}
          disabled={!email.trim() || (sent && code.length !== 6)}
        />
        {sent && (
          <>
            <Button
              title="Resend code"
              secondary
              onPress={send}
              disabled={busy}
            />
            <Button
              title="Use a different email"
              secondary
              onPress={() => {
                setSent(false);
                setCode("");
                setNotice("");
                setError("");
              }}
              disabled={busy}
            />
          </>
        )}
      </Card>
      <Body muted>
        Email verification confirms access to your inbox. Your email stays
        private and community activity never automatically enables dating.
      </Body>
      <Button
        title="Read the community rules"
        secondary
        onPress={() => router.push("/rules")}
      />
      {__DEV__ && (
        <Notice text="Local development: sign-in emails are captured in Mailpit at http://localhost:8025. They are not delivered externally." />
      )}
      <Button
        title="Account appeal & support"
        secondary
        onPress={() => router.push("/support")}
      />
      <Button
        title="Privacy summary"
        secondary
        onPress={() => router.push("/privacy")}
      />
    </Screen>
  );
}
