import { AppRegistry } from "react-native";
import App from "./App";
import { colors } from "./src/theme";
import ionicons from "@react-native-vector-icons/ionicons/fonts/Ionicons.ttf";
const style = document.createElement("style");
style.textContent = `
  @font-face {font-family: Ionicons; src: url('${ionicons}')}
  html, body, #root {height: 100%; margin: 0}
  body {background: ${colors.surfaceContainer}}
  #root {
    display: flex;
    max-width: 480px;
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
