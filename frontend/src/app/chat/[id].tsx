import { useState } from "react";
import { router, useLocalSearchParams } from "expo-router";
import { randomUUID } from "expo-crypto";
import {
  Screen,
  Card,
  Body,
  Label,
  Button,
  Field,
  Notice,
  Loading,
} from "../../components/ui";
import { api, message } from "../../lib/api";
import { useChat } from "../../features/chat/useChat";
export default function Chat() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const chat = useChat(id);
  const [body, setBody] = useState("");
  const [clientID, setClientID] = useState(randomUUID);
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(false);
  const [error, setError] = useState("");
  const [ending, setEnding] = useState(false);
  async function send() {
    setBusy(true);
    setFailed(false);
    setError("");
    try {
      await api("/matches/" + id + "/messages", {
        method: "POST",
        body: { body, client_id: clientID },
      });
      setBody("");
      setClientID(randomUUID());
      await chat.refresh();
    } catch (err) {
      setFailed(true);
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  async function unmatch() {
    setBusy(true);
    setError("");
    try {
      await api("/matches/" + id, { method: "DELETE" });
      setEnding(false);
      await chat.refresh();
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  async function hide() {
    try {
      await api("/matches/" + id + "/inbox", { method: "DELETE" });
      router.replace("/chats");
    } catch (err) {
      setError(message(err));
    }
  }
  return (
    <Screen
      title={chat.match?.display_name ?? "Your conversation"}
      subtitle={
        chat.match?.status === "ended"
          ? "This conversation has ended. You can still report past messages."
          : "A hello is a good place to start."
      }
      onRefresh={chat.refresh}
      refreshing={chat.loading}
    >
      <Notice text={error || chat.error} error />
      {chat.loading && <Loading />}
      {chat.match && (
        <>
          {chat.match.status === "active" && (
            <Button
              title="View profile"
              secondary
              onPress={() =>
                router.push("/dating-profile/" + chat.match!.user_id)
              }
            />
          )}
          {chat.next && (
            <Button
              title="Load older messages"
              secondary
              busy={chat.busy}
              onPress={chat.more}
            />
          )}
          {[...chat.items].reverse().map((m) => (
            <Card key={m.id}>
              <Label>{m.mine ? "You" : chat.match!.display_name}</Label>
              <Body>{m.body}</Body>
              <Body muted>
                {new Date(m.created_at).toLocaleString()}
                {m.mine ? (m.read ? " · Read" : " · Sent") : ""}
              </Body>
              {!m.mine && (
                <Button
                  title="Report message"
                  secondary
                  onPress={() =>
                    router.push({
                      pathname: "/report",
                      params: {
                        user_id: chat.match!.user_id,
                        message_id: m.id,
                      },
                    })
                  }
                />
              )}
            </Card>
          ))}
          {!chat.items.length && (
            <Body muted>
              No messages yet. Say something about a shared interest.
            </Body>
          )}
          {chat.match.status === "active" ? (
            <>
              <Card>
                <Field
                  label="Message"
                  value={body}
                  onChangeText={(v) => {
                    setBody(v);
                    setClientID(randomUUID());
                    setFailed(false);
                  }}
                  editable={!busy}
                  multiline
                  maxLength={2000}
                />
                <Notice
                  text={
                    busy
                      ? "Sending…"
                      : failed
                        ? "Not confirmed. Retry safely with the same message."
                        : undefined
                  }
                />
                <Button
                  title={failed ? "Retry message" : "Send message"}
                  busy={busy}
                  disabled={!body.trim()}
                  onPress={send}
                />
              </Card>
              <Button
                title={ending ? "Confirm unmatch" : "Unmatch"}
                secondary
                disabled={busy}
                onPress={() => (ending ? unmatch() : setEnding(true))}
              />
              {ending && (
                <>
                  <Body>
                    Sending stops for both people. This connection will not be
                    recreated automatically.
                  </Body>
                  <Button
                    title="Keep connection"
                    secondary
                    onPress={() => setEnding(false)}
                  />
                </>
              )}
            </>
          ) : (
            <Button
              title="Remove conversation from inbox"
              secondary
              onPress={hide}
            />
          )}
          <Button
            title="Report or block person"
            secondary
            onPress={() =>
              router.push({
                pathname: "/report",
                params: { user_id: chat.match!.user_id },
              })
            }
          />
        </>
      )}
      <Button
        title="Back to chats"
        secondary
        onPress={() => router.replace("/chats")}
      />
    </Screen>
  );
}
