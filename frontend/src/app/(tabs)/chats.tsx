import { router } from "expo-router";
import {
  Screen,
  Card,
  Body,
  Button,
  Notice,
  Loading,
} from "../../components/ui";
import { usePaged } from "../../lib/usePaged";
import { Match } from "../../features/dating/types";
export default function Chats() {
  const matches = usePaged<Match>("/matches");
  return (
    <Screen
      title="Good conversations."
      subtitle="Connections that go both ways."
      onRefresh={matches.refresh}
      refreshing={matches.loading}
    >
      <Notice text={matches.error} error />
      {matches.loading && <Loading />}
      {!matches.loading && !matches.items.length && (
        <Card>
          <Body>Your matches will appear here after a mutual like.</Body>
        </Card>
      )}
      {matches.items.map((m) => (
        <Card key={m.id}>
          <Button
            title={
              "Open conversation" +
              (m.unread ? " · " + m.unread + " unread" : "")
            }
            onPress={() => router.push("/chat/" + m.id)}
          />
          <Body>
            {m.display_name} · {m.status === "active" ? "Matched" : "Ended"}
          </Body>
          {m.status === "active" && (
            <Button
              title="View profile"
              secondary
              onPress={() => router.push(`/dating-profile/${m.user_id}`)}
            />
          )}
        </Card>
      ))}
      {matches.next && (
        <Button
          title="More matches"
          secondary
          busy={matches.busy}
          onPress={matches.more}
        />
      )}
      <Button title="Refresh matches" secondary onPress={matches.refresh} />
    </Screen>
  );
}
