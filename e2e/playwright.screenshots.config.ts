import { defineConfig } from "@playwright/test";

// Retakes the README's screenshots from the running stack (task screenshots).
export default defineConfig({
  testDir: "./screenshots",
  timeout: 60_000,
  retries: 0,
  workers: 1,
  reporter: [["list"]],
  use: {
    baseURL: process.env["BASE_URL"] ?? "http://localhost:8080",
  },
});
