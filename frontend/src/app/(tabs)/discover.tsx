import { useCallback, useState } from "react";
import { router, useFocusEffect } from "expo-router";
import {
  Screen,
  Card,
  Body,
  Button,
  Notice,
  Loading,
} from "../../components/ui";
import { api, message, Page } from "../../lib/api";
import { useResource } from "../../lib/useResource";
import { DatingProfile } from "../../features/dating/types";
import { ProfileCard } from "../../features/dating/ProfileCard";
export default function Discover() {
  const feed = useResource<Page<DatingProfile>>("/discovery");
  const refresh = feed.refresh;
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [matched, setMatched] = useState(false);
  const [notice, setNotice] = useState("");
  useFocusEffect(
    useCallback(() => {
      void refresh();
    }, [refresh]),
  );
  async function decide(target_id: string, action: string) {
    setBusy(true);
    setError("");
    try {
      const result = await api<{ match_id: string | null }>("/dating-actions", {
        method: "POST",
        body: { target_id, action },
      });
      setMatched(!!result.match_id);
      await refresh();
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  async function reconsider() {
    try {
      await api("/me/passes", { method: "DELETE" });
      await refresh();
    } catch (err) {
      setError(message(err));
    }
  }
  async function pause() {
    try {
      await api("/me/dating-profile/discovery", { method: "DELETE" });
      setNotice("Discovery paused. Your existing matches stay available.");
      await refresh();
    } catch (err) {
      setError(message(err));
    }
  }
  const person = feed.data?.items[0];
  return (
    <Screen
      title="A little more than a hello."
      subtitle="Meet through shared interests, at your own pace."
      onRefresh={refresh}
      refreshing={feed.loading}
    >
      <Button
        title="Your dating profile & preferences"
        secondary
        onPress={() => router.push("/dating-settings")}
      />
      <Notice text={error || feed.error} error />
      <Notice text={notice} />
      {matched && (
        <Card>
          <Body>It’s mutual. You have a new match.</Body>
          <Button
            title="See your matches"
            onPress={() => router.push("/chats")}
          />
        </Card>
      )}
      {feed.loading ? (
        <Loading />
      ) : person ? (
        <>
          <ProfileCard profile={person} />
          <Button
            title={`Like ${person.display_name}`}
            busy={busy}
            onPress={() => decide(person.id, "like")}
          />
          <Button
            title="Pass"
            secondary
            disabled={busy}
            onPress={() => decide(person.id, "pass")}
          />
          <Button
            title="Report or block"
            secondary
            onPress={() =>
              router.push({
                pathname: "/report",
                params: { user_id: person.id },
              })
            }
          />
        </>
      ) : (
        <Card>
          <Body>No new people right now.</Body>
          <Body muted>
            Enable your dating profile, check your preferences, or come back
            when more people join.
          </Body>
          <Button title="Refresh discovery" secondary onPress={refresh} />
        </Card>
      )}
      <Button
        title="Reconsider passed profiles"
        secondary
        disabled={busy}
        onPress={reconsider}
      />
      <Button
        title="Pause discovery"
        secondary
        disabled={busy}
        onPress={pause}
      />
    </Screen>
  );
}
