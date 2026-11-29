import { defineConfig } from "vite";

// In development, Vite serves the frontend on :5173 and forwards /api calls
// to the Go server on :8080, so the browser sees a single origin (no CORS).
export default defineConfig({
  server: {
    host: true,
    port: 5173,
    proxy: { "/api": "http://localhost:8080" },
  },
  build: { outDir: "dist" },
});
