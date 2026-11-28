import { defineConfig } from "@playwright/test";
export default defineConfig({
  testDir: "tests",
  fullyParallel: false,
  workers: 1,
  // Include Windows browser startup and async fixture cleanup in the case budget.
  // Assertion timeouts and the application's resource limits remain unchanged.
  timeout: 60000,
  use: {
    baseURL: process.env.REVIEW_URL || "http://127.0.0.1:47831",
    viewport: { width: 1440, height: 1000 },
    screenshot: "only-on-failure",
  },
  reporter: [["list"], ["html", { open: "never" }]],
  webServer:
    process.env.REVIEW_MANAGED_SERVER === "1"
      ? {
          command:
            '"..\\build\\bin\\NetWorkbench-review.exe" -listen 127.0.0.1:47839 -data-dir ../work/ci-review-' +
            process.pid,
          url: "http://127.0.0.1:47839/review-token",
          timeout: 30000,
          reuseExistingServer: false,
        }
      : undefined,
});
