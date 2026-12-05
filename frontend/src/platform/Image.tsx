import FastImage, { type FastImageProps } from "@d11/react-native-fast-image";
import { type ViewStyle, type StyleProp } from "react-native";
type Source = { uri: string; headers?: Record<string, string> };
type Props = Omit<FastImageProps, "source" | "resizeMode" | "style"> & {
  style?: StyleProp<ViewStyle>;
  source: Source;
  contentFit?: "cover" | "contain";
  cachePolicy?: "memory" | "none";
};
// The checked-in FastImage patch disables private-photo disk caching on both platforms.
export function Image({
  source,
  contentFit = "cover",
  cachePolicy = "none",
  style,
  ...props
}: Props) {
  return (
    <FastImage
      {...props}
      style={style as FastImageProps["style"]}
      source={{
        ...source,
        cache: cachePolicy === "none" ? "web" : "immutable",
      }}
      resizeMode={contentFit}
    />
  );
}
export function prefetchPhoto(source: Source) {
  FastImage.preload([{ ...source, cache: "immutable" }]);
}
export function clearPhotoCache() {
  void FastImage.clearMemoryCache();
}
