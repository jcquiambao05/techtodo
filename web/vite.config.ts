import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [react()],
  server: {
    host: "127.0.0.1",
    // During development, send API calls to the Go server.
    proxy: { "/api": "http://127.0.0.1:7070" },
  },
});
