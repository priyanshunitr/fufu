import { useState } from "react";
import { Redirect, router } from "../navigation";
import { Screen, Body, Button, Field, Notice, Loading } from "../components/ui";
import { useAuth } from "../features/auth/AuthProvider";
import { api, message } from "../lib/api";

export default function ChangePassword() {
  const { user, loading } = useAuth();
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [saved, setSaved] = useState(false);
  if (loading) return <Loading />;
  if (!user) return <Redirect href="/sign-in" />;
  async function save() {
    if (busy) return;
    setBusy(true);
    setError("");
    try {
      await api("/me/password", { method: "PUT", body: { current_password: current, new_password: next } });
      setCurrent("");
      setNext("");
      setSaved(true);
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <Screen title="Change password">
      {saved ? (
        <>
          <Body>Your password has been changed. Your other devices have been signed out.</Body>
          <Button title="Done" onPress={() => router.back()} />
        </>
      ) : (
        <>
          <Body>Choose at least 12 characters. You’ll stay signed in on this device; other devices will need your new password.</Body>
          <Field label="Current password" value={current} onChangeText={setCurrent} secureTextEntry autoCapitalize="none" autoCorrect={false} autoComplete="current-password" editable={!busy} />
          <Field label="New password" placeholder="At least 12 characters" value={next} onChangeText={setNext} secureTextEntry autoCapitalize="none" autoCorrect={false} autoComplete="new-password" editable={!busy} />
          <Notice text={error} error />
          <Button title="Save password" busy={busy} disabled={!current || !next} onPress={save} />
        </>
      )}
    </Screen>
  );
}
