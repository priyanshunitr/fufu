import { copyFile } from "node:fs/promises";

await copyFile(
  new URL("../node_modules/@react-native-vector-icons/ionicons/LICENSE", import.meta.url),
  new URL("../vercel/public/ionicons-license.txt", import.meta.url),
);
