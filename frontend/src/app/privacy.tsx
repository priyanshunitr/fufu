import { router } from "expo-router";
import { Screen, Card, Body, Label, Button } from "../components/ui";
export default function Privacy() {
  return (
    <Screen
      title="Your space. Your choices."
      subtitle="Local development privacy summary"
    >
      <Card>
        <Label>What this build stores</Label>
        <Body>
          Email and birthday for sign-in and age eligibility; community
          activity; optional dating preferences and photos; matches and
          messages; reports and support requests.
        </Body>
        <Label>Who can see it</Label>
        <Body>
          Community members see community posts and replies. Dating profiles
          require reciprocal visibility or an existing match. Messages belong to
          match participants. Authorized moderators see reported evidence and
          support requests.
        </Body>
        <Label>Leaving and deletion</Label>
        <Body>
          Leaving a community keeps your content until you remove it. Pausing
          discovery keeps existing matches. Account deletion hides your account
          and revokes sessions immediately, then the worker removes account
          records and media. Anonymous empty reply placeholders may remain.
        </Body>
        <Label>Local retention</Label>
        <Body>
          Expired sessions and sign-in codes are cleaned automatically.
          Notifications and resolved support requests expire after 30 days.
          Backups are separate; a production retention policy and support
          contact must be established before release.
        </Body>
        <Label>Development only</Label>
        <Body>
          Email stays in local Mailpit. No push notifications, analytics
          provider or public hosting is configured. Email verification is not
          identity or student-status verification.
        </Body>
      </Card>
      <Button
        title="Support & feedback"
        secondary
        onPress={() => router.push("/support")}
      />
      <Button
        title="Back"
        secondary
        onPress={() =>
          router.canGoBack() ? router.back() : router.replace("/sign-in")
        }
      />
    </Screen>
  );
}
