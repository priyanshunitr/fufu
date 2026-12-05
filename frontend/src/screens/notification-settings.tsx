import { useState } from "react";
import { Switch } from "react-native";
import { router } from "../navigation";
import { Screen, Card, Label, Button, Notice, Loading } from "../components/ui";
import { api, message } from "../lib/api";
import { useResource } from "../lib/useResource";
type Preferences = { community: boolean; dating: boolean };
function Form({ initial }: { initial: Preferences }) {
  const [value, setValue] = useState(initial);
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  async function save() {
    setBusy(true);
    setError("");
    try {
      await api("/me/notification-preferences", { method: "PUT", body: value });
      setNotice(
        "Preferences saved. Existing notifications stay in your inbox.",
      );
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <>
      <Card>
        <Label>Community reply notifications</Label>
        <Switch
          accessibilityLabel="Community notifications"
          value={value.community}
          onValueChange={(community) => setValue((v) => ({ ...v, community }))}
        />
        <Label>Match and message notifications</Label>
        <Switch
          accessibilityLabel="Dating notifications"
          value={value.dating}
          onValueChange={(dating) => setValue((v) => ({ ...v, dating }))}
        />
      </Card>
      <Notice text={error} error />
      <Notice text={notice} />
      <Button
        title="Save notification preferences"
        busy={busy}
        onPress={save}
      />
    </>
  );
}
export default function Settings() {
  const data = useResource<Preferences>("/me/notification-preferences");
  return (
    <Screen
      title="A little quieter, if you like."
      subtitle="Choose which in-app notifications you receive."
    >
      <Notice text={data.error} error />
      {data.loading && <Loading />}
      {data.data && <Form initial={data.data} />}
      <Button title="Back" secondary onPress={() => router.back()} />
    </Screen>
  );
}
