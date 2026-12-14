/// <reference types="vitest/config" />
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// In development the browser talks to Vite; /api and the auth endpoints go to the services, so
// everything stays same-origin like it is behind the gateway.
const apiTarget = process.env["VITE_API_TARGET"] ?? "http://127.0.0.1:8081";

export default defineConfig({
  plugins: [react()],
  build: {
    // The only chunk past Vite's 500 kB default is three.js in ReplicaViewer (about 660 kB),
    // loaded lazily and only behind the ship-replicas flag; the app's own entry is about 450 kB.
    chunkSizeWarningLimit: 700,
  },
  server: {
    // All interfaces, so a phone on the same network can load http://<laptop-ip>:5173 and
    // live-reload while developing.
    host: true,
    port: 5173,
    strictPort: true,
    proxy: {
      "/api": apiTarget,
    },
  },
  test: {
    environment: "jsdom",
    globals: true,
    setupFiles: ["./src/test/setup.ts"],
    restoreMocks: true,
  },
});
