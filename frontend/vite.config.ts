import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import { API_ORIGIN } from "./src/config";
import type { ProxyOptions } from "vite";

// Only forward same-origin browser traffic from the loopback preview.
const apiProxy: ProxyOptions = {
  target: process.env.FUFU_WEB_PROXY || API_ORIGIN,
  changeOrigin: true,
  bypass(req) {
    const origin = req.headers.origin;
    if (!/^(localhost|127\.0\.0\.1)(:\d+)?$/.test(req.headers.host ?? "") ||
        (origin && origin !== "http://" + req.headers.host) ||
        req.headers["sec-fetch-site"] === "cross-site") {
      return false;
    }
    // The upstream receives a server-side request after the origin check.
    delete req.headers.origin;
    delete req.headers.referer;
  },
};
export default defineConfig({
  plugins: [react()],
  build: {
    rollupOptions: {
      output: {
        manualChunks: {
          "react-native-web": ["react-native-web"],
        },
      },
    },
  },
  server: {
    host: "127.0.0.1", port: 8081, strictPort: true, cors: false,
    proxy: { "/api/v1/": apiProxy, "/health/": apiProxy },
  },
  optimizeDeps: {
    esbuildOptions: {
      resolveExtensions: [
        ".web.tsx",
        ".web.ts",
        ".web.js",
        ".tsx",
        ".ts",
        ".jsx",
        ".js",
        ".json",
      ],
    },
  },
  resolve: {
    alias: [{ find: /^react-native$/, replacement: "react-native-web" }],
    extensions: [
      ".web.tsx",
      ".web.ts",
      ".web.js",
      ".tsx",
      ".ts",
      ".jsx",
      ".js",
      ".json",
    ],
  },
  define: {
    // React Native Web cancels interrupted Animated springs and timings via global.
    global: "globalThis",
    __DEV__: "false",
    "process.env.NODE_ENV": JSON.stringify(
      process.env.NODE_ENV || "development",
    ),
  },
});
