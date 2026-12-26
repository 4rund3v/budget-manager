import react from "@vitejs/plugin-react";
import { VitePWA } from "vite-plugin-pwa";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [
    react(),
    VitePWA({
      registerType: "autoUpdate",
      workbox: { navigateFallbackDenylist: [/^\/api\//] },
      manifest: {
        name: "Budget Manager",
        short_name: "Budget",
        display: "standalone",
        theme_color: "#0b6b5d",
        background_color: "#ffffff",
        icons: [{ src: "/icon.svg", sizes: "any", type: "image/svg+xml", purpose: "any" }],
      },
    }),
  ],
  server: { proxy: { "/api": "http://localhost:8080" } },
  // The form tests type like a person, which can pass the usual 5 seconds on a busy computer.
  test: { environment: "jsdom", restoreMocks: true, testTimeout: 20_000 },
});
