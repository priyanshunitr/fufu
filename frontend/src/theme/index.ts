// Warm orange is paired with ink for readable actions. Use ember for text on white.
export const colors = {
  background: "#FFFFFF",
  card: "#FFFFFF",
  ink: "#171614",
  muted: "#62605D",
  line: "#E8E6E2",
  outline: "#88847F",
  primary: "#171614",
  onPrimary: "#FFFFFF",
  orange: "#FF781F",
  ember: "#A43B00",
  primaryContainer: "#FFE5D2",
  onPrimaryContainer: "#47200A",
  surfaceContainer: "#F6F5F2",
  secondaryContainer: "#F1F0ED",
  onSecondaryContainer: "#211F1D",
  coral: "#A43B00",
  soft: "#F6F5F2",
  sage: "#FFE5D2",
  danger: "#B32722",
  like: "#246A50",
  blue: "#315F86",
  gold: "#795900",
  purple: "#67517C",
};

export const type = {
  headline: {
    fontSize: 34,
    lineHeight: 40,
    fontWeight: "800",
    letterSpacing: -1.4,
  },
  title: {
    fontSize: 21,
    lineHeight: 27,
    fontWeight: "700",
    letterSpacing: -0.55,
  },
  body: { fontSize: 16, lineHeight: 24 },
  label: {
    fontSize: 15,
    lineHeight: 20,
    fontWeight: "700",
    letterSpacing: -0.2,
  },
  section: {
    fontSize: 18,
    lineHeight: 24,
    fontWeight: "700",
    letterSpacing: -0.45,
  },
} as const;
