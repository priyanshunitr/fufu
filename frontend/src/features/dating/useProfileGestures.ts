import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  Animated,
  type GestureResponderEvent,
  PanResponder,
  Platform,
  type View,
} from "react-native";
import type { DatingProfile } from "./types";

export type ProfilePaging = {
  profile: DatingProfile;
  previousProfile?: DatingProfile;
  nextProfile?: DatingProfile;
  disabled?: boolean;
  onBrowse: (profile: DatingProfile, direction: -1 | 1) => boolean;
  onDecide: (profile: DatingProfile, action: "like" | "pass") => boolean;
};

const useNativeDriver = Platform.OS !== "web";
type Movement = -1 | 1 | "like" | "pass";

export function useProfileGestures({
  profile,
  previousProfile,
  nextProfile,
  disabled,
  onBrowse,
  onDecide,
}: ProfilePaging) {
  const viewport = useRef<React.ComponentRef<typeof View>>(null);
  const [size, setSize] = useState({ width: 0, height: 0 });
  const { width, height } = size;
  const [busy, setBusy] = useState(false);
  const locked = useRef(false);
  const dragged = useRef(false);
  const drag = useRef<{ axis: "x" | "y"; dx: number; dy: number } | null>(null);
  const [x] = useState(() => new Animated.Value(0));
  const [y] = useState(() => new Animated.Value(0));

  function onTap(action: () => void) {
    return ({ nativeEvent }: GestureResponderEvent) => {
      // Browsers can synthesize a click after a drag over a nested button.
      if (
        dragged.current &&
        "detail" in nativeEvent &&
        nativeEvent.detail !== 0
      )
        return;
      action();
    };
  }
  const reset = useCallback(() => {
    drag.current = null;
    if (locked.current) return;
    for (const value of [x, y])
      Animated.spring(value, {
        toValue: 0,
        useNativeDriver,
        friction: 9,
      }).start();
  }, [x, y]);
  const move = useCallback(
    async (movement: Movement) => {
      if (locked.current || disabled || !height) return;
      if (
        (movement === -1 && !previousProfile) ||
        (movement === 1 && !nextProfile)
      ) {
        reset();
        return;
      }
      locked.current = true;
      setBusy(true);
      let accepted = false;
      try {
        const vertical = typeof movement === "number";
        const finished = await new Promise<boolean>((resolve) =>
          Animated.timing(vertical ? y : x, {
            toValue: vertical
              ? -movement * height
              : (movement === "like" ? 1 : -1) * (width + 200),
            duration: 220,
            useNativeDriver,
          }).start((result) => resolve(result.finished)),
        );
        if (finished)
          accepted = vertical
            ? onBrowse(profile, movement)
            : onDecide(profile, movement);
      } catch (error) {
        console.error("Could not complete swipe", error);
      } finally {
        locked.current = false;
        setBusy(false);
        if (!accepted) {
          x.setValue(0);
          y.setValue(0);
        }
      }
    },
    [
      disabled,
      height,
      width,
      nextProfile,
      previousProfile,
      reset,
      x,
      y,
      onBrowse,
      onDecide,
      profile,
    ],
  );

  const responder = useMemo(
    () =>
      PanResponder.create({
        onStartShouldSetPanResponderCapture: () => {
          dragged.current = false;
          return false;
        },
        onMoveShouldSetPanResponder: (_, g) => {
          if (
            disabled ||
            locked.current ||
            !height ||
            Math.max(Math.abs(g.dx), Math.abs(g.dy)) <= 10
          )
            return false;
          // PanResponder resets the deltas on grant. Keep the first movement
          // for quick flicks and lock ambiguous drags to browsing.
          drag.current = {
            axis: Math.abs(g.dx) > Math.abs(g.dy) * 1.5 ? "x" : "y",
            dx: g.dx,
            dy: g.dy,
          };
          return true;
        },
        onPanResponderGrant: () => {
          dragged.current = true;
          x.setValue(0);
          y.setValue(0);
        },
        onPanResponderMove: (_, g) => {
          const start = drag.current;
          if (locked.current || !start) return;
          if (start.axis === "x") x.setValue(start.dx + g.dx);
          else {
            const dy = start.dy + g.dy;
            const available = dy < 0 ? nextProfile : previousProfile;
            y.setValue(
              available ? Math.max(-height, Math.min(height, dy)) : dy * 0.12,
            );
          }
        },
        onPanResponderRelease: (_, g) => {
          const start = drag.current;
          drag.current = null;
          if (disabled || locked.current || !start) return reset();
          const dx = start.dx + g.dx,
            dy = start.dy + g.dy;
          if (start.axis === "y" && Math.abs(dy) > Math.min(height * 0.16, 90))
            void move(dy < 0 ? 1 : -1);
          else if (
            start.axis === "x" &&
            Math.abs(dx) >
              Math.max(Math.abs(dy) * 1.5, Math.min(width * 0.25, 110))
          )
            void move(dx > 0 ? "like" : "pass");
          else reset();
        },
        onPanResponderTerminate: reset,
        onPanResponderTerminationRequest: () => Platform.OS === "web",
      }),
    [disabled, height, width, nextProfile, previousProfile, x, y, move, reset],
  );

  useEffect(() => {
    if (Platform.OS !== "web") return;
    const node = viewport.current as unknown as HTMLElement;
    let distance = 0,
      last = 0;
    function wheel(event: WheelEvent) {
      if (event.ctrlKey || Math.abs(event.deltaX) >= Math.abs(event.deltaY))
        return;
      event.preventDefault();
      if (locked.current || drag.current) return;
      if (event.timeStamp - last > 150 || distance * event.deltaY < 0)
        distance = 0;
      last = event.timeStamp;
      distance += event.deltaY * (event.deltaMode === 0 ? 1 : 40);
      if (Math.abs(distance) >= 32) {
        void move(distance > 0 ? 1 : -1);
        distance = 0;
      }
    }
    node.addEventListener("wheel", wheel, { passive: false });
    return () => node.removeEventListener("wheel", wheel);
  }, [move]);
  return {
    viewport,
    setSize,
    height,
    width,
    x,
    y,
    busy,
    move,
    onTap,
    panHandlers: responder.panHandlers,
  };
}
