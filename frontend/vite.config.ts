/// <reference types="vitest/config" />
import react from "@vitejs/plugin-react";
import { defineConfig, loadEnv, type Plugin } from "vite";
import { pagePolicy, securityHeaders } from "./scripts/csp.ts";
import { apiBaseUrl } from "./src/config.ts";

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
    preview: { port: 4173, headers: securityHeaders(apiUrl) },
    test: {
      environment: "jsdom",
      include: ["src/**/*.test.{ts,tsx}", "scripts/**/*.test.ts"],
      setupFiles: ["./src/test-setup.ts"],
      restoreMocks: true,
    },
  };
});
