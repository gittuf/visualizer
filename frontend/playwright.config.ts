import { defineConfig } from "@playwright/test";

export default defineConfig({
  testDir: "./tests",
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  use: {
    baseURL: "http://127.0.0.1:3107",
    browserName: "chromium",
    viewport: { width: 1600, height: 1000 },
    screenshot: "only-on-failure",
  },
  webServer: {
    command: `${process.env.CI ? "npm run start" : "npm run dev"} -- --hostname 127.0.0.1 --port 3107`,
    url: "http://127.0.0.1:3107",
    reuseExistingServer: !process.env.CI,
  },
});
