import { Image as NativeImage, type ImageProps } from "react-native";
type Source = { uri: string; headers?: Record<string, string> };
type Props = Omit<ImageProps, "source"> & {
  source: Source;
  contentFit?: "cover" | "contain";
  cachePolicy?: "memory" | "none";
};
const prefetched = new Map<string, HTMLImageElement>();
export function Image({
  contentFit = "cover",
  cachePolicy: _cachePolicy,
  ...props
}: Props) {
  return <NativeImage {...props} resizeMode={contentFit} />;
}
export function prefetchPhoto(source: Source) {
  if (prefetched.has(source.uri)) return;
  const image = new window.Image();
  image.src = source.uri;
  prefetched.set(source.uri, image);
  if (prefetched.size > 20) prefetched.delete(prefetched.keys().next().value!);
}
export function clearPhotoCache() {
  prefetched.clear();
}
