import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    strictPort: true,
    watch: { ignored: ["**/.mygo/**", "**/build/**"] },
    proxy: {
      "/api": "http://127.0.0.1:5174",
      "/media": "http://127.0.0.1:5174",
    },
  },
});
