import { useState } from "react";
import { router, useLocalSearchParams } from "../navigation";
import { Screen, Body, Button, Field, Notice } from "../components/ui";
import { api, message } from "../lib/api";
export default function ReportScreen() {
  const params = useLocalSearchParams<{
    user_id: string;
    post_id?: string;
    comment_id?: string;
    message_id?: string;
  }>();
  const [category, setCategory] = useState("harassment");
  const [details, setDetails] = useState("");
  const [busy, setBusy] = useState(false);
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");
  async function report() {
    setBusy(true);
    setError("");
    try {
      const target = params.message_id
        ? { message_id: params.message_id }
        : params.comment_id
          ? { comment_id: params.comment_id }
          : params.post_id
            ? { post_id: params.post_id }
            : { user_id: params.user_id };
      await api("/reports", {
        method: "POST",
        body: { ...target, category, details },
      });
      setNotice("Report submitted. Track its status in Account.");
      setDetails("");
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  async function block() {
    setBusy(true);
    setError("");
    try {
      await api(`/me/blocks/${params.user_id}`, { method: "PUT" });
      router.replace("/communities");
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <Screen
      title="Your comfort comes first."
      subtitle="Reports go to moderators. Your identity is not shared with the reported person."
    >
      {["harassment", "spam", "inappropriate", "privacy", "other"].map((v) => (
        <Button
          key={v}
          title={`${category === v ? "Selected: " : ""}${v}`}
          secondary
          onPress={() => setCategory(v)}
        />
      ))}
      <Field
        label="What happened?"
        value={details}
        onChangeText={setDetails}
        multiline
        maxLength={1000}
      />
      <Notice text={error} error />
      <Notice text={notice} />
      <Button
        title="Submit report"
        onPress={report}
        busy={busy}
        disabled={!details.trim()}
      />
      <Body muted>
        Blocking hides each of you from the other in feeds, discovery and
        communication.
      </Body>
      <Button
        title="Block this person"
        secondary
        onPress={block}
        disabled={busy}
      />
      <Button title="Back" secondary onPress={() => router.back()} />
    </Screen>
  );
}
