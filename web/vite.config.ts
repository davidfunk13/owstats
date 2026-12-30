import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

import { API_PREFIX } from "./src/config/api.ts";

const API_ORIGIN = "http://localhost:8000";
const WEB_PORT = 3000;

export default defineConfig({
  plugins: [react()],
  build: { assetsInlineLimit: 0 },
  resolve: { tsconfigPaths: true },
  server: {
    port: WEB_PORT,
    strictPort: true,
    proxy: {
      [API_PREFIX]: {
        target: API_ORIGIN,
        rewrite: (path) => path.slice(API_PREFIX.length),
      },
    },
  },
  test: {
    environment: "jsdom",
    unstubGlobals: true,
  },
});
