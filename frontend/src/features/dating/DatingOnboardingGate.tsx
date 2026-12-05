import type { PropsWithChildren } from "react";
import { Redirect } from "../../navigation";
import { Button, Loading, Notice, Screen } from "../../components/ui";
import type { Page } from "../../lib/api";
import { useResource } from "../../lib/useResource";
import { isDatingProfileComplete } from "./readiness";
import type { DatingSettings } from "./types";

export function DatingOnboardingGate({ children }: PropsWithChildren) {
  const profile = useResource<DatingSettings | null>("/me/dating-profile");
  const photos = useResource<Page<{ id: string }>>("/me/photos");
  if (profile.loading || photos.loading) return <Loading />;
  if (profile.error || photos.error) {
    return (
      <Screen title="Check your profile">
        <Notice text={profile.error || photos.error} error />
        <Button title="Try again" onPress={() => {
          void profile.refresh();
          void photos.refresh();
        }} />
      </Screen>
    );
  }
  if (!isDatingProfileComplete(profile.data, photos.data?.items.length ?? 0))
    return <Redirect href="/onboarding-dating" />;
  return children;
}
