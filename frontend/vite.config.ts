import path from "node:path";
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import { apiPathOf } from "./server/apiPathOf";

const apiURL = process.env.API_URL ?? "http://localhost:8080";

export default defineConfig({
  server: {
    host: "0.0.0.0",
    port: 5173,
    watch: {
      usePolling: true,
    },
    proxy: {
      "/api": apiURL,
      "^/(llms\\.txt|sitemap\\.xml|.*\\.md)$": {
        target: apiURL,
        rewrite: (path) => apiPathOf(path, false) ?? path,
      },
    },
  },
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: {
      "@": path.resolve(import.meta.dirname, "src"),
    },
  },
});
