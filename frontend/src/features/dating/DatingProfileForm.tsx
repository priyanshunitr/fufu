import { useState } from "react";
import { Switch } from "react-native";
import { Card, Body, Label, Button, Field, Notice } from "../../components/ui";
import { api, message } from "../../lib/api";
import { DatingSettings } from "./types";
import { datingValidationError } from "./readiness";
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
export function DatingProfileForm({
  initial,
  onboarding = false,
  photoReady = false,
  onSaved,
  onSavingChange,
}: {
  initial: DatingSettings | null;
  onboarding?: boolean;
  photoReady?: boolean;
  onSaved?: () => void;
  onSavingChange?: (saving: boolean) => void;
}) {
  const [values, setValues] = useState(
    initial ?? {
      ...defaults,
      interested_in: onboarding ? [] : defaults.interested_in,
    },
  );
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
  const payload = {
    ...values,
    bio: values.bio.trim(),
    min_age: Number(min),
    max_age: Number(max),
    discoverable: onboarding || values.discoverable,
  };
  const validation = datingValidationError(payload);
  async function save() {
    if (busy) return;
    if (validation || (onboarding && !photoReady)) {
      setError(validation || "Add a photo and wait for it to finish uploading.");
      return;
    }
    setBusy(true);
    onSavingChange?.(true);
    setError("");
    try {
      await api("/me/dating-profile", {
        method: "PUT",
        body: payload,
      });
      onSaved?.();
      setNotice(
        payload.discoverable
          ? "Your dating profile is visible to people with reciprocal preferences."
          : "Saved. Discovery is paused. Existing matches remain available.",
      );
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
      onSavingChange?.(false);
    }
  }
  return (
    <>
      <Card>
        <Field
          editable={!busy}
          label="About you (at least 10 characters)"
          placeholder="What do you enjoy? What makes you, you?"
          value={values.bio}
          onChangeText={(v) => field("bio", v)}
          multiline
          maxLength={500}
        />
        {!onboarding && (
          <Field
            editable={!busy}
            label="A good first conversation starts with… (optional)"
            value={values.prompt}
            onChangeText={(v) => field("prompt", v)}
            multiline
            maxLength={300}
          />
        )}
        <Label>Your gender</Label>
        {["man", "woman", "nonbinary"].map((v) => (
          <Button
            key={v}
            title={(values.gender === v ? "Selected: " : "") + v}
            secondary
            disabled={busy}
            onPress={() => field("gender", v)}
          />
        ))}
        <Label>Interested in</Label>
        {["man", "woman", "nonbinary"].map((v) => (
          <Button
            key={v}
            title={(values.interested_in.includes(v) ? "Selected: " : "") + v}
            secondary
            disabled={busy}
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
          editable={!busy}
          label="Minimum age (18+)"
          value={min}
          onChangeText={setMin}
          keyboardType="number-pad"
          maxLength={3}
        />
        <Field
          editable={!busy}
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
            disabled={busy}
            onPress={() => field("intention", v)}
          />
        ))}
      </Card>
      {!onboarding && (
        <Card>
          <Label>Show shared communities on my dating profile</Label>
          <Switch
            disabled={busy}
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
            disabled={busy}
            accessibilityLabel="Enable dating discovery"
            value={values.discoverable}
            onValueChange={(v) => field("discoverable", v)}
          />
          <Body muted>
            Requires a photo and a bio of at least 10 characters. Pausing keeps
            your community activity and existing matches.
          </Body>
        </Card>
      )}
      {onboarding && (
        <Body muted>
          Tapping Start swiping makes your completed profile visible to people
          with matching preferences. You can pause discovery in settings anytime.
        </Body>
      )}
      <Notice text={error} error />
      <Notice text={notice} />
      <Button
        title={onboarding ? "Start swiping" : "Save dating preferences"}
        onPress={save}
        busy={busy}
        disabled={onboarding && !photoReady}
      />
    </>
  );
}
