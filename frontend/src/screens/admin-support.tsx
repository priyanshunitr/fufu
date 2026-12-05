import { useState } from "react";
import { router } from "../navigation";
import {
  Screen,
  Card,
  Body,
  Button,
  Field,
  Notice,
  Loading,
} from "../components/ui";
import { api, message, Page } from "../lib/api";
import { useResource } from "../lib/useResource";
import { useAuth } from "../features/auth/AuthProvider";
type Ticket = {
  id: string;
  user_id: string | null;
  email: string;
  body: string;
  status: string;
};
export default function AdminSupport() {
  const { user } = useAuth();
  const tickets = useResource<Page<Ticket>>("/admin/support");
  const [response, setResponse] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [confirm, setConfirm] = useState("");
  async function resolve(id: string, restore_account = false) {
    setBusy(true);
    setError("");
    try {
      await api("/admin/support/" + id, {
        method: "PATCH",
        body: { response, restore_account },
      });
      setResponse("");
      setConfirm("");
      await tickets.refresh();
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <Screen
      title="Support inbox."
      subtitle="Requires a recently verified platform moderator session."
    >
      <Notice text={error || tickets.error} error />
      {tickets.loading && <Loading />}
      <Button
        title="Verify moderator session"
        secondary
        onPress={() => router.push("/admin")}
      />
      <Field
        label="Response for next action"
        value={response}
        onChangeText={setResponse}
        multiline
        maxLength={2000}
      />
      {tickets.data?.items.map((t) => (
        <Card key={t.id}>
          <Body>
            {t.email} · {t.status}
          </Body>
          {!t.user_id && (
            <Body muted>
              Public appeal: sender identity is unverified. Validate the account
              history before restoring access.
            </Body>
          )}
          <Body>{t.body}</Body>
          <Button
            title="Resolve request"
            disabled={busy || !response.trim()}
            onPress={() => resolve(t.id)}
          />
          {user?.role === "admin" && (
            <Button
              title={
                confirm === t.id
                  ? "Confirm restore suspended account"
                  : "Restore account after review"
              }
              secondary
              disabled={busy || !response.trim()}
              onPress={() =>
                confirm === t.id ? resolve(t.id, true) : setConfirm(t.id)
              }
            />
          )}
        </Card>
      ))}
      <Button title="Back" secondary onPress={() => router.back()} />
    </Screen>
  );
}
