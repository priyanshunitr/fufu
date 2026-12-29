import { useState } from "react";
import { Introduction } from "../../features/chat/Introduction";
import { router, useLocalSearchParams } from "../../navigation";
import { Screen, Button, Notice, Loading } from "../../components/ui";
import { useResource } from "../../lib/useResource";
import { DatingProfile } from "../../features/dating/types";
import { ProfileCard } from "../../features/dating/ProfileCard";
export default function Profile() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const [writing, setWriting] = useState(false);
  const data = useResource<DatingProfile>("/dating-profiles/" + id, {
    live: true,
  });
  return (
    <Screen title={data.data?.display_name ?? "Profile"}>
      <Notice text={data.error} error />
      {data.loading && <Loading />}
      {data.data && (
        <>
          {data.data.pending_like && (
            <Button title="Message" onPress={() => setWriting(true)} />
          )}
          {writing && (
            <Introduction
              person={{
                id,
                display_name: data.data.display_name,
                photo_id: data.data.photos[0] ?? null,
              }}
              close={() => setWriting(false)}
              sent={(thread) => router.replace("/chat/" + thread)}
            />
          )}
          <ProfileCard profile={data.data} />
          <Button
            title="Report or block"
            secondary
            onPress={() =>
              router.push({ pathname: "/report", params: { user_id: id } })
            }
          />
        </>
      )}
      <Button title="Back" secondary onPress={() => router.back()} />
    </Screen>
  );
}
