import { StyleSheet, Text, View } from "react-native";
import { Image } from "../../platform/Image";
import { Body, Label } from "../../components/ui";
import { photoSource } from "../../lib/api";
import { colors as c } from "../../theme";
import { DatingProfile } from "./types";
export function ProfileCard({ profile: p }: { profile: DatingProfile }) {
  return (
    <View style={{ gap: 22 }}>
      {!!p.photos[0] && (
        <Image
          source={photoSource(p.photos[0])}
          accessibilityLabel="Profile photo 1"
          style={styles.photo}
          contentFit="cover"
          cachePolicy="none"
        />
      )}
      <Text style={styles.name}>
        {p.display_name} <Text style={{ fontWeight: "400" }}>{p.age}</Text>
      </Text>
      <View style={styles.section}>
        <Label>Looking for</Label>
        <Text style={styles.intent}>{p.intention.replaceAll("_", " ")}</Text>
      </View>
      <View style={styles.section}>
        <Label>About me</Label>
        <Body>{p.bio}</Body>
      </View>
      {!!p.prompt && (
        <View style={styles.section}>
          <Label>A good first conversation starts with…</Label>
          <Body>{p.prompt}</Body>
        </View>
      )}
      <View style={styles.section}>
        <Label>Interests</Label>
        <View style={styles.tags}>
          {p.interests.map((i) => (
            <View
              key={i}
              style={[
                styles.tag,
                p.shared_interests.includes(i) && {
                  borderColor: c.primary,
                  backgroundColor: c.sage,
                },
              ]}
            >
              <Text style={{ color: c.ink, fontSize: 14 }}>{i}</Text>
            </View>
          ))}
        </View>
      </View>
      {!!p.shared_communities.length && (
        <View style={styles.section}>
          <Label>Communities in common</Label>
          <Body>{p.shared_communities.join(", ")}</Body>
        </View>
      )}
      {p.photos.slice(1).map((id, i) => (
        <Image
          key={id}
          source={photoSource(id)}
          accessibilityLabel={"Profile photo " + (i + 2)}
          style={styles.photo}
          contentFit="cover"
          cachePolicy="none"
        />
      ))}
    </View>
  );
}
const styles = StyleSheet.create({
  photo: { width: "100%", aspectRatio: 0.8, borderRadius: 14 },
  name: { color: c.ink, fontSize: 28, fontWeight: "400", lineHeight: 36 },
  section: {
    borderBottomWidth: 1,
    borderBottomColor: c.line,
    paddingBottom: 20,
    gap: 12,
  },
  intent: {
    fontSize: 19,
    color: c.ink,
    fontWeight: "600",
    textTransform: "capitalize",
  },
  tags: { flexDirection: "row", flexWrap: "wrap", gap: 9 },
  tag: {
    borderRadius: 8,
    borderWidth: 1,
    borderColor: c.line,
    paddingHorizontal: 15,
    paddingVertical: 9,
  },
});
