import { test as base, expect } from "@playwright/test";
import type { SessionInfo } from "../src/shared/types";

// A shared review database keeps history realistic, but each test owns its
// connections. Release them after the test so later cases see the real budget.
export const test = base.extend<{ releaseSessions: void }>({
  releaseSessions: [
    async ({ page, request }, use) => {
      await use();
      // Finish intercepted responses before Playwright disposes their context,
      // then stop timers so teardown cannot race another polling request.
      await page.unrouteAll({ behavior: "wait" });
      await page.goto("about:blank");
      const token = await (await request.get("/review-token")).text();
      const call = (method: string, args: unknown[]) =>
        request.post("/api/" + method, {
          headers: { "X-Review-Token": token },
          data: args,
        });
      const response = await call("Sessions", []);
      expect(response.ok()).toBeTruthy();
      const sessions: SessionInfo[] = (await response.json()).result;
      for (const session of sessions) {
        if (session.manualId)
          expect(
            (await call("CloseTerminal", [session.manualId])).ok(),
          ).toBeTruthy();
        if (session.connected) {
          await expect
            .poll(
              async () => (await call("Disconnect", [session.deviceId])).ok(),
              { timeout: 10000 },
            )
            .toBeTruthy();
        }
      }
    },
    { auto: true },
  ],
});
export { expect };
export type { Page } from "@playwright/test";
