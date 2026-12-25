import { useState } from "react";
import { Switch, View } from "react-native";
import { Body, Label, Button, Field, Notice, ChoiceChip, s } from "../../components/ui";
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
  onSaved?: (value: DatingSettings) => void;
  onSavingChange?: (saving: boolean) => void;
}) {
  const [draft, setDraft] = useState<DatingSettings | null>(null);
  const values = draft ?? initial ?? {
    ...defaults,
    interested_in: onboarding ? [] : defaults.interested_in,
  };
  const [ages, setAges] = useState<{ min: string; max: string } | null>(null);
  const min = ages?.min ?? String(values.min_age);
  const max = ages?.max ?? String(values.max_age);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  function field<K extends keyof DatingSettings>(
    key: K,
    value: DatingSettings[K],
  ) {
    setDraft({ ...values, [key]: value });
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
      onSaved?.(payload);
      setDraft(null);
      setAges(null);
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
    <View style={{ gap: 24 }}>
      <Field
        editable={!busy}
        label="Bio"
        helper="At least 10 characters. A couple of sentences is enough."
        placeholder="What do you enjoy doing?"
        value={values.bio}
        onChangeText={(v) => field("bio", v)}
        multiline
        maxLength={500}
      />
      {!onboarding && (
        <Field
          editable={!busy}
          label="Conversation starter (optional)"
          value={values.prompt}
          onChangeText={(v) => field("prompt", v)}
          multiline
          maxLength={300}
        />
      )}
      <View style={{ gap: 4 }}>
        <Label>Your gender</Label>
        <View style={s.row}>
          {[["man", "Man"], ["woman", "Woman"], ["nonbinary", "Non-binary"]].map(([value, label]) => (
            <ChoiceChip key={value} label={label} selected={values.gender === value} disabled={busy} onPress={() => field("gender", value)} />
          ))}
        </View>
      </View>
      <View style={{ gap: 4 }}>
        <Label>Who would you like to meet?</Label>
        <Body muted>Select all that apply.</Body>
        <View style={s.row}>
          {[["man", "Men"], ["woman", "Women"], ["nonbinary", "Non-binary"]].map(([value, label]) => (
            <ChoiceChip key={value} label={label} multiple selected={values.interested_in.includes(value)} disabled={busy}
              onPress={() => field("interested_in", values.interested_in.includes(value)
                ? values.interested_in.filter((x) => x !== value) : [...values.interested_in, value])} />
          ))}
        </View>
      </View>
      <View style={{ gap: 12 }}>
        <Label>Preferred age range</Label>
        <View style={{ flexDirection: "row", gap: 16 }}>
          <View style={{ flex: 1 }}><Field editable={!busy} label="From" value={min} onChangeText={(v) => setAges({ min: v, max })} keyboardType="number-pad" maxLength={3} /></View>
          <View style={{ flex: 1 }}><Field editable={!busy} label="To" value={max} onChangeText={(v) => setAges({ min, max: v })} keyboardType="number-pad" maxLength={3} /></View>
        </View>
        <Body muted>18 and over.</Body>
      </View>
      <View style={{ gap: 4 }}>
        <Label>What are you looking for?</Label>
        <View style={s.row}>
          {[["relationship", "Relationship"], ["casual", "Something casual"], ["figuring_it_out", "Figuring it out"]].map(([value, label]) => (
            <ChoiceChip key={value} label={label} selected={values.intention === value} disabled={busy} onPress={() => field("intention", value)} />
          ))}
        </View>
      </View>
      {!onboarding && <View style={{ gap: 24 }}>
        <View style={{ flexDirection: "row", alignItems: "center", gap: 16 }}>
          <View style={{ flex: 1, gap: 4 }}><Label>Shared communities</Label><Body muted>Shown only when both people choose to share.</Body></View>
          <Switch disabled={busy} accessibilityLabel="Show shared communities" value={values.show_communities} onValueChange={(v) => field("show_communities", v)} />
        </View>
        <View style={{ flexDirection: "row", alignItems: "center", gap: 16 }}>
          <View style={{ flex: 1, gap: 4 }}><Label>Discovery</Label><Body muted>Pause to hide your profile. Your matches stay.</Body></View>
          <Switch disabled={busy} accessibilityLabel="Enable dating discovery" value={values.discoverable} onValueChange={(v) => field("discoverable", v)} />
        </View>
      </View>}
      {onboarding && <Body muted>Your profile becomes visible when you start swiping. You can pause discovery in settings.</Body>}
      <Notice text={error} error />
      <Notice text={notice} />
      <Button title={onboarding ? "Start swiping" : "Save preferences"} onPress={save} busy={busy} disabled={onboarding && !photoReady} />
    </View>
  );
}
