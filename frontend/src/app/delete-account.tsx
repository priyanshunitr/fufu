import { useState } from "react";
import { router } from "expo-router";
import { Screen, Body, Button, Field, Notice } from "../components/ui";
import { api, message } from "../lib/api";
import { useAuth } from "../features/auth/AuthProvider";
export default function DeleteAccount() {
  const { user, clearSession } = useAuth();
  const [code, setCode] = useState("");
  const [confirmation, setConfirmation] = useState("");
  const [busy, setBusy] = useState(false);
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");
  async function requestCode() {
    setBusy(true);
    setError("");
    try {
      await api("/auth/request-code", {
        method: "POST",
        body: { email: user?.email },
      });
      setNotice(
        "Check your email for a fresh code. Wait 60 seconds before resending.",
      );
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  async function remove() {
    setBusy(true);
    setError("");
    try {
      await api("/me", { method: "DELETE", body: { code, confirmation } });
      clearSession();
      router.replace("/sign-in");
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <Screen
      title="Leave on your terms."
      subtitle="Deleting your account cannot be undone."
    >
      <Body>
        Your profile is hidden and all sessions end immediately. The cleanup
        worker removes your photos, posts, messages, matches and account
        records. Replies may leave an empty anonymous placeholder.
      </Body>
      <Body muted>
        Local backups are managed separately and must expire under the
        deployment retention policy before public launch. This local build has
        no external data processors.
      </Body>
      <Button
        title="Send deletion verification code"
        onPress={requestCode}
        busy={busy}
      />
      <Field
        label="Fresh email code"
        value={code}
        onChangeText={setCode}
        keyboardType="number-pad"
        maxLength={6}
      />
      <Field
        label="Type DELETE to confirm"
        value={confirmation}
        onChangeText={setConfirmation}
        autoCapitalize="characters"
      />
      <Notice text={notice} />
      <Notice text={error} error />
      <Button
        title="Permanently delete my account"
        onPress={remove}
        busy={busy}
        disabled={code.length !== 6 || confirmation !== "DELETE"}
      />
      <Button title="Keep my account" secondary onPress={() => router.back()} />
    </Screen>
  );
}
