import { launchImageLibrary } from "react-native-image-picker";
import CropPicker from "react-native-image-crop-picker";
export async function pickPhoto(): Promise<FormData | null> {
  const result = await launchImageLibrary({
    mediaType: "photo",
    selectionLimit: 1,
    quality: 0.8,
  });
  if (result.didCancel) return null;
  if (result.errorCode)
    throw new Error(result.errorMessage || "Could not open your photos.");
  const asset = result.assets?.[0];
  if (!asset?.uri) throw new Error("No photo was selected.");
  try {
    const cropped = await CropPicker.openCropper({
      path: asset.uri,
      width: 1200,
      height: 1600,
      freeStyleCropEnabled: true,
      compressImageQuality: 0.8,
      mediaType: "photo",
    });
    const form = new FormData();
    form.append("photo", {
      uri: cropped.path,
      name: "profile.jpg",
      type: cropped.mime,
    } as unknown as Blob);
    return form;
  } catch (error) {
    if (
      error &&
      typeof error === "object" &&
      "code" in error &&
      error.code === "E_PICKER_CANCELLED"
    )
      return null;
    throw error;
  }
}
