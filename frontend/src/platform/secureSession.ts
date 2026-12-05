import * as Keychain from "react-native-keychain";
const options = { service: "com.priyanshunitr.fufu.session" };
export async function getToken() {
  const stored = await Keychain.getGenericPassword(options);
  return stored ? stored.password : null;
}
export async function setToken(token: string | null) {
  if (token) await Keychain.setGenericPassword("session", token, options);
  else await Keychain.resetGenericPassword(options);
}
