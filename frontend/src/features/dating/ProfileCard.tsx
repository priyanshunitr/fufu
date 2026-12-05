import { View } from "react-native";
import { Image } from "expo-image";
import { Card, Body, Label } from "../../components/ui";
import { photoSource } from "../../lib/api";
import { DatingProfile } from "./types";
export function ProfileCard({ profile: p }: { profile: DatingProfile }) {
  return (
    <Card>
      <Label>
        {p.display_name}, {p.age}
      </Label>
      <Body muted>{p.intention.replaceAll("_", " ")}</Body>
      {p.photos.map((id, i) => (
        <Image
          key={id}
          source={photoSource(id)}
          accessibilityLabel={"Profile photo " + (i + 1)}
          style={{
            width: "100%",
            height: i === 0 ? 320 : 200,
            borderRadius: 14,
          }}
          contentFit="cover"
          cachePolicy="none"
        />
      ))}
      <Body>{p.bio}</Body>
      {!!p.prompt && (
        <View>
          <Label>A good first conversation starts with…</Label>
          <Body>{p.prompt}</Body>
        </View>
      )}
      <Body muted>
        Interests: {p.interests.join(", ") || "Still exploring"}
      </Body>
      {p.shared_interests.length > 0 && (
        <Body>In common: {p.shared_interests.join(", ")}</Body>
      )}
      {p.shared_communities.length > 0 && (
        <Body>Shared communities: {p.shared_communities.join(", ")}</Body>
      )}
    </Card>
  );
}
