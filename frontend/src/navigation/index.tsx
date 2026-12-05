import { useEffect } from "react";
import {
  CommonActions,
  StackActions,
  createNavigationContainerRef,
  useRoute,
  type NavigatorScreenParams,
} from "@react-navigation/native";
import {
  resolveDestination,
  type Destination,
  type screenNames,
  type tabNames,
} from "./routes";
export { useFocusEffect } from "@react-navigation/native";

export type RootParams = {
  [K in (typeof screenNames)[number]]:
    | Record<string, string | undefined>
    | undefined;
} & {
  tabs: NavigatorScreenParams<{ [K in (typeof tabNames)[number]]: undefined }>;
};
export const navigationRef = createNavigationContainerRef<RootParams>();
let pending: (() => void) | undefined;
export function flushNavigation() {
  const action = pending;
  pending = undefined;
  action?.();
}
function go(destination: Destination, mode: "push" | "replace" | "navigate") {
  const route = resolveDestination(destination);
  const action = () => {
    if (mode === "replace")
      navigationRef.dispatch(StackActions.replace(route.name, route.params));
    else if (mode === "push" && route.name !== "tabs")
      navigationRef.dispatch(StackActions.push(route.name, route.params));
    else
      navigationRef.dispatch(CommonActions.navigate(route.name, route.params));
  };
  if (navigationRef.isReady()) action();
  else pending = action;
}
export const router = {
  push: (href: Destination) => go(href, "push"),
  replace: (href: Destination) => go(href, "replace"),
  navigate: (href: Destination) => go(href, "navigate"),
  back: () => {
    if (navigationRef.canGoBack()) navigationRef.goBack();
  },
  canGoBack: () => navigationRef.isReady() && navigationRef.canGoBack(),
};
export function Redirect({ href }: { href: Destination }) {
  const serialized = JSON.stringify(href);
  useEffect(() => {
    router.replace(JSON.parse(serialized));
  }, [serialized]);
  return null;
}
export function useLocalSearchParams<T extends Record<string, unknown>>() {
  return (useRoute().params ?? {}) as T;
}
