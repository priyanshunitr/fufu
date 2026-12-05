import { useState } from "react";
import { Redirect, router } from "../navigation";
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
import { useAuth } from "../features/auth/AuthProvider";
type Report = {
  id: string;
  category: string;
  details: string;
  status: string;
  target_user_id: string;
  post_id: string | null;
  comment_id: string | null;
  message_id: string | null;
  evidence: { title?: string; body?: string };
};
export default function Admin() {
  const { user, loading } = useAuth();
  const [code, setCode] = useState("");
  const [items, setItems] = useState<Report[]>([]);
  const [note, setNote] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [verified, setVerified] = useState(false);
  if (loading) return <Loading />;
  if (!user || (user.role === "member" && !user.community_moderator))
    return <Redirect href="/" />;
  async function load() {
    const page = await api<Page<Report>>("/admin/reports");
    setItems(page.items);
  }
  async function verify() {
    setBusy(true);
    setError("");
    try {
      await api("/admin/step-up", { method: "POST", body: { code } });
      setVerified(true);
      setCode("");
      await load();
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  async function act(id: string, action: string) {
    setBusy(true);
    setError("");
    try {
      await api(`/admin/reports/${id}`, {
        method: "PATCH",
        body: { action, note },
      });
      setNote("");
      await load();
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <Screen
      title="Keep the room welcoming."
      subtitle="Moderation actions are recorded and require recent verification."
    >
      <Notice text={error} error />
      <Card>
        <Field
          label="Authenticator code"
          value={code}
          onChangeText={setCode}
          keyboardType="number-pad"
          maxLength={6}
        />
        <Button title="Verify moderator session" onPress={verify} busy={busy} />
      </Card>
      {verified && (
        <>
          <Field
            label="Review note for the next action"
            value={note}
            onChangeText={setNote}
            multiline
            maxLength={1000}
          />
          {!items.length && <Body muted>No reports to review.</Body>}
          {items.map((r) => (
            <Card key={r.id}>
              <Body>
                {r.category} · {r.status}
              </Body>
              <Body>{r.details}</Body>
              <Body>
                {r.evidence.title} {r.evidence.body}
              </Body>
              {(r.post_id || r.comment_id || r.message_id) && (
                <Button
                  title="Remove reported content"
                  secondary
                  disabled={busy || !note.trim()}
                  onPress={() => act(r.id, "remove")}
                />
              )}
              <Button
                title="Mark reviewed"
                secondary
                disabled={busy || !note.trim()}
                onPress={() => act(r.id, "reviewed")}
              />
              <Button
                title="Record a warning"
                secondary
                disabled={busy || !note.trim()}
                onPress={() => act(r.id, "warn")}
              />
              {user.role !== "member" && (
                <Button
                  title="Suspend reported account"
                  disabled={busy || !note.trim()}
                  onPress={() => act(r.id, "suspend")}
                />
              )}
            </Card>
          ))}
        </>
      )}
      {user.role !== "member" && (
        <Button
          title="Support inbox"
          secondary
          onPress={() => router.push("/admin-support")}
        />
      )}
      <Button
        title="Community management & action history"
        secondary
        onPress={() => router.push("/admin-tools")}
      />
      <Button title="Back" secondary onPress={() => router.back()} />
    </Screen>
  );
}
