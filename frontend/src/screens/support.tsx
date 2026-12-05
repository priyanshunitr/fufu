import { useState } from "react";
import { router } from "../navigation";
import { Screen, Card, Body, Button, Field, Notice } from "../components/ui";
import { api, message, Page } from "../lib/api";
import { useAuth } from "../features/auth/AuthProvider";
import { useResource } from "../lib/useResource";
type Ticket = {
  id: string;
  category: string;
  body: string;
  status: string;
  response: string;
};
export default function Support() {
  const { user } = useAuth();
  const history = useResource<Page<Ticket>>(user ? "/me/support" : null);
  const [category, setCategory] = useState("help");
  const [email, setEmail] = useState("");
  const [body, setBody] = useState("");
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  async function send() {
    setBusy(true);
    setError("");
    try {
      await api(user ? "/support/tickets" : "/support/appeals", {
        method: "POST",
        body: { email, body, category: user ? category : "appeal" },
      });
      setBody("");
      setNotice(
        "Saved for local review. This development build has no staffed support service.",
      );
      await history.refresh();
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <Screen
      title={user ? "We’re listening." : "Account appeal"}
      subtitle="Local support inbox. A moderation owner must be assigned before launch."
    >
      {user ? (
        ["help", "appeal", "feedback"].map((v) => (
          <Button
            key={v}
            title={(v === category ? "Selected: " : "") + v}
            secondary
            onPress={() => setCategory(v)}
          />
        ))
      ) : (
        <>
          <Body>
            Appeals do not automatically restore access. A moderator must review
            the request.
          </Body>
          <Field
            label="Account email"
            value={email}
            onChangeText={setEmail}
            autoCapitalize="none"
            keyboardType="email-address"
          />
        </>
      )}
      <Field
        label="How can we help?"
        value={body}
        onChangeText={setBody}
        multiline
        maxLength={2000}
      />
      <Notice text={error || history.error} error />
      <Notice text={notice} />
      <Button
        title="Submit request"
        busy={busy}
        disabled={!body.trim() || (!user && !email.trim())}
        onPress={send}
      />
      {history.data?.items.map((t) => (
        <Card key={t.id}>
          <Body>
            {t.category} · {t.status}
          </Body>
          <Body>{t.body}</Body>
          {!!t.response && <Body>Response: {t.response}</Body>}
        </Card>
      ))}
      <Button
        title="Back"
        secondary
        onPress={() =>
          router.canGoBack() ? router.back() : router.replace("/sign-in")
        }
      />
    </Screen>
  );
}
