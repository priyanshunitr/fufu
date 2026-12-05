import { useState } from "react";
import { router } from "../navigation";
import {
  Screen,
  Card,
  Body,
  Label,
  Button,
  Field,
  Notice,
} from "../components/ui";
import { api, message, Page } from "../lib/api";
import { useResource } from "../lib/useResource";
import { useAuth } from "../features/auth/AuthProvider";
import { Community } from "../features/community/types";
function CommunityForm({
  item,
  refresh,
}: {
  item?: Community;
  refresh: () => Promise<void>;
}) {
  const [name, setName] = useState(item?.name ?? "");
  const [description, setDescription] = useState(item?.description ?? "");
  const [rules, setRules] = useState(
    item?.rules ?? "Be respectful. Stay on topic.",
  );
  const [slug, setSlug] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  async function save(status: string) {
    setBusy(true);
    setError("");
    try {
      await api("/admin/communities" + (item ? "/" + item.id : ""), {
        method: item ? "PATCH" : "POST",
        body: { name, description, rules, slug: item?.slug ?? slug, status },
      });
      setNotice("Community saved.");
      await refresh();
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }
  return (
    <Card>
      <Label>
        {item ? item.name + " · " + item.status : "Create a community"}
      </Label>
      {!item && (
        <Field
          label="URL slug"
          value={slug}
          onChangeText={setSlug}
          autoCapitalize="none"
          maxLength={40}
        />
      )}
      <Field
        label="Community name"
        value={name}
        onChangeText={setName}
        maxLength={50}
      />
      <Field
        label="Description"
        value={description}
        onChangeText={setDescription}
        multiline
        maxLength={500}
      />
      <Field
        label="Rules"
        value={rules}
        onChangeText={setRules}
        multiline
        maxLength={2000}
      />
      <Notice text={error} error />
      <Notice text={notice} />
      <Button
        title="Save community"
        busy={busy}
        onPress={() => save(item?.status ?? "active")}
      />
      {item && (
        <Button
          title={
            item.status === "active"
              ? "Archive as read-only"
              : "Reopen community"
          }
          secondary
          disabled={busy}
          onPress={() => save(item.status === "active" ? "archived" : "active")}
        />
      )}
    </Card>
  );
}
export default function AdminTools() {
  const { user } = useAuth();
  const overview = useResource<{
    open_reports: number;
    open_support: number;
    pending_deletions: number;
    migrations: number;
  }>(user?.role !== "member" ? "/admin/overview" : null);
  const actions =
    useResource<
      Page<{ id: string; action: string; note: string; created_at: string }>
    >("/admin/actions");
  const communities = useResource<Page<Community>>(
    user?.role === "admin" ? "/communities" : null,
  );
  return (
    <Screen
      title="Keep things running."
      subtitle="Requires recent moderator verification."
    >
      <Button
        title="Verify session"
        secondary
        onPress={() => router.push("/admin")}
      />
      <Notice
        text={overview.error || actions.error || communities.error}
        error
      />
      {overview.data && (
        <Card>
          <Body>Open reports: {overview.data.open_reports}</Body>
          <Body>Support requests: {overview.data.open_support}</Body>
          <Body>Pending deletions: {overview.data.pending_deletions}</Body>
          <Body>Applied migrations: {overview.data.migrations}</Body>
        </Card>
      )}
      {user?.role === "admin" && (
        <>
          <CommunityForm refresh={communities.refresh} />
          {communities.data?.items.map((c) => (
            <CommunityForm
              key={c.id + c.status}
              item={c}
              refresh={communities.refresh}
            />
          ))}
        </>
      )}
      <Label>Recent moderation history</Label>
      {actions.data?.items.map((a) => (
        <Card key={a.id}>
          <Body>
            {a.action} · {new Date(a.created_at).toLocaleString()}
          </Body>
          <Body>{a.note}</Body>
        </Card>
      ))}
      <Button title="Back" secondary onPress={() => router.back()} />
    </Screen>
  );
}
