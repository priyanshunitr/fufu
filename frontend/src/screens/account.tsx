import { useState } from "react";
import { Redirect, router } from "../navigation";
import { Screen, Card, Body, Button, Notice, Loading } from "../components/ui";
import { api, message, Page } from "../lib/api";
import { useResource } from "../lib/useResource";
import { AuthOptions, useAuth } from "../features/auth/AuthProvider";
export default function Account() {
  const { user, loading, signOut } = useAuth();
  const authOptions = useResource<AuthOptions>("/auth/options");
  const sessions = useResource<
    Page<{ id: string; label: string; current: boolean }>
  >(user ? "/me/sessions" : null, { live: true });
  const blocks = useResource<Page<{ id: string; display_name: string }>>(
    user?.onboarded ? "/me/blocks" : null,
    { live: true },
  );
  const reports = useResource<
    Page<{ id: string; category: string; status: string }>
  >(user?.onboarded ? "/me/reports" : null, { live: true });
  const [error, setError] = useState("");
  if (loading) return <Loading />;
  if (!user) return <Redirect href="/sign-in" />;
  async function action(path: string, refresh: () => Promise<void>) {
    setError("");
    try {
      await api(path, { method: "DELETE" });
      await refresh();
    } catch (err) {
      setError(message(err));
    }
  }
  return (
    <Screen
      title="Your account."
      subtitle="Control who can reach you and where you’re signed in."
    >
      <Notice
        text={error || sessions.error || blocks.error || reports.error}
        error
      />
      {authOptions.data?.mode === "password" && (
        <Button title="Change password" secondary onPress={() => router.push("/change-password")} />
      )}
      <Card>
        <Body>Signed-in devices</Body>
        {sessions.data?.items.map((v) => (
          <Card key={v.id}>
            <Body muted>
              {v.label || "Unknown device"}
              {v.current ? " · This device" : ""}
            </Body>
            <Button
              title={v.current ? "Sign out here" : "Revoke this session"}
              secondary
              onPress={() => {
                if (v.current)
                  void signOut()
                    .then(() => router.replace("/sign-in"))
                    .catch((err) => setError(message(err)));
                else void action(`/me/sessions/${v.id}`, sessions.refresh);
              }}
            />
          </Card>
        ))}
      </Card>
      <Card>
        <Body>Blocked people</Body>
        {!blocks.data?.items.length && <Body muted>No blocked accounts.</Body>}
        {blocks.data?.items.map((v) => (
          <Card key={v.id}>
            <Body>{v.display_name}</Body>
            <Button
              title="Unblock"
              secondary
              onPress={() => action(`/me/blocks/${v.id}`, blocks.refresh)}
            />
          </Card>
        ))}
      </Card>
      <Card>
        <Body>Your reports</Body>
        {!reports.data?.items.length && (
          <Body muted>No reports submitted.</Body>
        )}
        {reports.data?.items.map((v) => (
          <Body key={v.id}>
            {v.category} · {v.status}
          </Body>
        ))}
      </Card>
      <Body muted>
        Your email and birthday are private. Joining communities does not enable
        dating.
      </Body>
      <Button title="Back" secondary onPress={() => router.back()} />
    </Screen>
  );
}
