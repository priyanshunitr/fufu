import { useState } from "react";
import { router } from "../navigation";
import { Screen, Body, Button, Field, Notice } from "../components/ui";
import { api, message } from "../lib/api";
import { AuthOptions, useAuth } from "../features/auth/AuthProvider";
import { useResource } from "../lib/useResource";
export default function DeleteAccount() {
  const { user, clearSession } = useAuth();
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const options = useResource<AuthOptions>("/auth/options");
  const needsPassword = options.data?.mode === "password";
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
      await api("/me", { method: "DELETE", body: { ...(needsPassword ? { password } : { code }), confirmation } });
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
        Backups are managed separately. See the privacy notice for retention
        and contact support if you need help with deletion.
      </Body>
      {needsPassword ? (
        <Field label="Current password" value={password} onChangeText={setPassword} secureTextEntry autoCapitalize="none" autoCorrect={false} autoComplete="current-password" editable={!busy} />
      ) : options.data ? <>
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
      </> : null}
      <Field
        label="Type DELETE to confirm"
        value={confirmation}
        onChangeText={setConfirmation}
        autoCapitalize="characters"
      />
      <Notice text={notice} />
      <Notice text={error || options.error} error />
      {!!options.error && <Button title="Retry" secondary onPress={options.refresh} />}
      <Button
        title="Permanently delete my account"
        onPress={remove}
        busy={busy}
        disabled={!options.data || (needsPassword ? !password : code.length !== 6) || confirmation !== "DELETE"}
      />
      <Button title="Keep my account" secondary onPress={() => router.back()} />
    </Screen>
  );
}
