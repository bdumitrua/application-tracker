import { fileURLToPath } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) },
  },
  server: {
    proxy: {
      "/api": {
        target: process.env.TRACKER_API ?? "http://127.0.0.1:8080",
        // the API compares Origin with Host, so the browser's Host must reach it unchanged
        changeOrigin: false,
      },
    },
  },
  test: { include: ["src/**/*.test.ts"] },
});
