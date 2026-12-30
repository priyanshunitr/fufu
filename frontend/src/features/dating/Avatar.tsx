import { View } from "react-native";
import { Image } from "../../platform/Image";
import { Ionicons } from "@react-native-vector-icons/ionicons/static";
import { useResource } from "../../lib/useResource";
import { photoSource } from "../../lib/api";
import { DatingProfile } from "./types";
import { colors as c } from "../../theme";
export function Avatar({
  userID,
  photoID,
  size = 64,
}: {
  userID?: string;
  photoID?: string;
  size?: number;
}) {
  const profile = useResource<DatingProfile>(
    userID ? "/dating-profiles/" + userID : null,
  );
  const id = photoID ?? profile.data?.photos[0];
  return (
    <View
      style={{
        width: size,
        height: size,
        borderRadius: size / 2,
        overflow: "hidden",
        backgroundColor: c.soft,
        alignItems: "center",
        justifyContent: "center",
      }}
    >
      {id ? (
        <Image
          source={photoSource(id)}
          style={{
            position: "absolute",
            top: 0,
            width: size,
            height: size * 1.15,
          }}
          contentFit="cover"
          cachePolicy="none"
        />
      ) : (
        <Ionicons name="person" color="#B6BBC3" size={size * 0.5} />
      )}
    </View>
  );
}
