import "@fontsource-variable/dm-sans";
import { AppRegistry } from "react-native";
import App from "./App";
import { colors } from "./src/theme";
import ionicons from "@react-native-vector-icons/ionicons/fonts/Ionicons.ttf";
const style = document.createElement("style");
style.textContent = `
  @font-face {font-family: Ionicons; src: url('${ionicons}')}
  body [dir], body input, body textarea, body button {
    font-family: 'DM Sans Variable', system-ui, sans-serif;
    -webkit-font-smoothing: antialiased;
  }
  #root :focus-visible, [role="dialog"] :focus-visible {
    outline: 3px solid ${colors.ember};
    outline-offset: -3px;
    box-shadow: inset 0 0 0 5px white;
  }
  @media (hover:hover) {
    [role=button]:not([aria-disabled=true]):hover, [role=tab]:hover { filter: brightness(.94) }
  }
  html, body, #root {height: 100%; margin: 0}
  body {background: ${colors.surfaceContainer}}
  #root {
    display: flex;
    max-width: 1120px;
    margin-inline: auto;
    overflow: hidden;
    background: ${colors.background};
  }
`;
document.head.appendChild(style);
AppRegistry.registerComponent("fufu", () => App);
AppRegistry.runApplication("fufu", {
  initialProps: {},
  rootTag: document.getElementById("root") as unknown as Parameters<
    typeof AppRegistry.runApplication
  >[1]["rootTag"],
});
