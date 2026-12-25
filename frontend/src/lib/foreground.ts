import { AppState } from "react-native";

// Only the foreground client needs fresh data. Resume immediately after a
// device switch instead of waiting for the next scheduled check.
export function watchForeground(refresh: () => void) {
  const timer = setInterval(() => {
    if (AppState.currentState === "active") refresh();
  }, 12_000);
  const subscription = AppState.addEventListener("change", (state) => {
    if (state === "active") refresh();
  });
  return () => {
    clearInterval(timer);
    subscription.remove();
  };
}
