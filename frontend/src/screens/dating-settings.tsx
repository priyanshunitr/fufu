import { router } from "../navigation";
import { Screen, Button, Notice, Loading } from "../components/ui";
import { useResource } from "../lib/useResource";
import { DatingSettings } from "../features/dating/types";
import { DatingProfileForm } from "../features/dating/DatingProfileForm";
export default function Settings() {
  const data = useResource<DatingSettings | null>("/me/dating-profile");
  return (
    <Screen
      title="Discovery settings"
      subtitle="Dating is optional. Your community profile stays separate."
    >
      <Button
        title="Manage private photos"
        secondary
        onPress={() => router.push("/photos")}
      />
      <Notice text={data.error} error />
      {data.loading ? <Loading /> : !data.error && <DatingProfileForm initial={data.data} />}
      <Button
        title="Back to discovery"
        secondary
        onPress={() => router.replace("/discover")}
      />
    </Screen>
  );
}
