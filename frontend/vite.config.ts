/// <reference types="vitest/config" />
import react from "@vitejs/plugin-react";
import { defineConfig, loadEnv, type Plugin } from "vite";
import { pagePolicy, securityHeaders } from "./scripts/csp.ts";
import { apiBaseUrl } from "./src/config.ts";

export const DEV_PORT = 5173;
export const PREVIEW_PORT = 4173;

/** Adds the Content-Security-Policy meta tag to the built page (not in dev, where Vite injects inline scripts). */
function cspMeta(apiUrl: string): Plugin {
  return {
    name: "csp-meta",
    apply: "build",
    transformIndexHtml: () => [
      {
        tag: "meta",
        attrs: { "http-equiv": "Content-Security-Policy", content: pagePolicy(apiUrl) },
        injectTo: "head-prepend",
      },
    ],
  };
}

export default defineConfig(({ mode }) => {
  const apiUrl = apiBaseUrl(loadEnv(mode, process.cwd(), "VITE_")["VITE_API_URL"]);
  return {
    plugins: [react(), cspMeta(apiUrl)],
    build: { sourcemap: false, assetsInlineLimit: 0 },
    // The two origins the backend allows by default (ALLOWED_ORIGINS, D-009): http://localhost:5173 and :4173.
    server: { host: "localhost", port: DEV_PORT, strictPort: true },
    preview: { host: "localhost", port: PREVIEW_PORT, strictPort: true, headers: securityHeaders(apiUrl) },
    test: {
      environment: "jsdom",
      include: ["src/**/*.test.{ts,tsx}", "scripts/**/*.test.ts"],
      setupFiles: ["./src/test-setup.ts"],
      restoreMocks: true,
    },
  };
});
