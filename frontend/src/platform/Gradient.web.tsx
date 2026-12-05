import { View, type ViewProps } from "react-native";
export function LinearGradient({
  colors,
  locations,
  start: _start,
  end: _end,
  ...props
}: ViewProps & {
  colors: string[];
  locations?: number[];
  start?: object;
  end?: object;
}) {
  return (
    <View
      {...props}
      style={[
        props.style,
        {
          backgroundImage: `linear-gradient(to bottom, ${colors.map((color, i) => `${color}${locations?.[i] === undefined ? "" : ` ${locations[i] * 100}%`}`).join(",")})`,
        } as ViewProps["style"],
      ]}
    />
  );
}
