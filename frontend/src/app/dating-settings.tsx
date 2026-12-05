import { useState } from "react";
import { router } from "expo-router";
import { Switch } from "react-native";
import {
  Screen,
  Card,
  Body,
  Label,
  Button,
  Field,
  Notice,
  Loading,
} from "../components/ui";
import { api, message } from "../lib/api";
import { useResource } from "../lib/useResource";
import { DatingSettings } from "../features/dating/types";
const defaults: DatingSettings = {
  bio: "",
  prompt: "",
  gender: "",
  interested_in: ["man", "woman", "nonbinary"],
  min_age: 18,
  max_age: 30,
  intention: "figuring_it_out",
  discoverable: false,
  show_communities: false,
};
function Form({ initial }: { initial: DatingSettings | null }) {
  const [values, setValues] = useState(initial ?? defaults);
  const [min, setMin] = useState(String(values.min_age));
  const [max, setMax] = useState(String(values.max_age));
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  function field<K extends keyof DatingSettings>(
    key: K,
    value: DatingSettings[K],
  ) {
    setValues((v) => ({ ...v, [key]: value }));
    setNotice("");
  }
  async function save() {
    setBusy(true);
    setError("");
    try {
      await api("/me/dating-profile", {
        method: "PUT",
        body: { ...values, min_age: Number(min), max_age: Number(max) },
      });
      setNotice(
        values.discoverable
          ? "Your dating profile is visible to people with reciprocal preferences."
          : "Saved. Discovery is paused. Existing matches remain available.",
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
        <Field
          label="Dating bio"
          value={values.bio}
          onChangeText={(v) => field("bio", v)}
          multiline
          maxLength={500}
        />
        <Field
          label="A good first conversation starts with…"
          value={values.prompt}
          onChangeText={(v) => field("prompt", v)}
          multiline
          maxLength={300}
        />
        <Label>Your gender</Label>
        {["man", "woman", "nonbinary"].map((v) => (
          <Button
            key={v}
            title={(values.gender === v ? "Selected: " : "") + v}
            secondary
            onPress={() => field("gender", v)}
          />
        ))}
        <Label>Interested in</Label>
        {["man", "woman", "nonbinary"].map((v) => (
          <Button
            key={v}
            title={(values.interested_in.includes(v) ? "Selected: " : "") + v}
            secondary
            onPress={() =>
              field(
                "interested_in",
                values.interested_in.includes(v)
                  ? values.interested_in.filter((x) => x !== v)
                  : [...values.interested_in, v],
              )
            }
          />
        ))}
        <Field
          label="Minimum age (18+)"
          value={min}
          onChangeText={setMin}
          keyboardType="number-pad"
          maxLength={3}
        />
        <Field
          label="Maximum age"
          value={max}
          onChangeText={setMax}
          keyboardType="number-pad"
          maxLength={3}
        />
        <Label>Looking for</Label>
        {["relationship", "casual", "figuring_it_out"].map((v) => (
          <Button
            key={v}
            title={
              (values.intention === v ? "Selected: " : "") +
              v.replaceAll("_", " ")
            }
            secondary
            onPress={() => field("intention", v)}
          />
        ))}
      </Card>
      <Card>
        <Label>Show shared communities on my dating profile</Label>
        <Switch
          accessibilityLabel="Show shared communities"
          value={values.show_communities}
          onValueChange={(v) => field("show_communities", v)}
        />
        <Body muted>
          Only shared communities are shown, and only when both people choose
          this.
        </Body>
        <Label>Enable dating discovery</Label>
        <Switch
          accessibilityLabel="Enable dating discovery"
          value={values.discoverable}
          onValueChange={(v) => field("discoverable", v)}
        />
        <Body muted>
          Requires a photo and a bio of at least 10 characters. Pausing keeps
          your community activity and existing matches.
        </Body>
      </Card>
      <Notice text={error} error />
      <Notice text={notice} />
      <Button
        title="Save dating preferences"
        onPress={save}
        busy={busy}
        disabled={!values.gender || !values.interested_in.length}
      />
    </>
  );
}
export default function Settings() {
  const data = useResource<DatingSettings | null>("/me/dating-profile");
  return (
    <Screen
      title="Make room for a connection."
      subtitle="Dating is optional. Your community profile stays separate."
    >
      <Button
        title="Manage private photos"
        secondary
        onPress={() => router.push("/photos")}
      />
      <Notice text={data.error} error />
      {data.loading ? <Loading /> : !data.error && <Form initial={data.data} />}
      <Button
        title="Back to discovery"
        secondary
        onPress={() => router.replace("/discover")}
      />
    </Screen>
  );
}
