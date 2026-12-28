import { defineConfig, devices } from "@playwright/test";

/**
 * Playwright takes the README screenshots (`mise run docs:screenshots`). Both servers are started fresh, on
 * ports of their own, so a running development instance is neither used nor changed.
 */
export default defineConfig({
  testDir: "./e2e",
  workers: 1,
  maxFailures: 1,
  reporter: "list",
  timeout: 120_000,
  expect: { timeout: 15_000 },
  use: {
    ...devices["Desktop Chrome"],
    baseURL: "http://localhost:4100",
    viewport: { width: 1440, height: 900 },
    deviceScaleFactor: 2,
    colorScheme: "light",
    // Charts are drawn at once instead of animated.
    contextOptions: { reducedMotion: "reduce" },
    locale: "en-GB",
    timezoneId: "Europe/Berlin",
  },
  webServer: [
    {
      command: "./e2e/serve-backend.sh",
      url: "http://localhost:4101/api/config",
      reuseExistingServer: false,
      timeout: 300_000,
    },
    {
      command:
        "E2E_PORT=4100 E2E_API_TARGET=http://localhost:4101 npm run dev -- --bypass-lock",
      url: "http://localhost:4100",
      reuseExistingServer: false,
      stdout: "ignore",
    },
  ],
});
