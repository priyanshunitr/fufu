import { copyFile } from "node:fs/promises";

await copyFile(
  new URL("../node_modules/@react-native-vector-icons/ionicons/LICENSE", import.meta.url),
  new URL("../dist/ionicons-license.txt", import.meta.url),
);
