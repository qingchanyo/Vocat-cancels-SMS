import { expect, test, type Page } from "@playwright/test";

async function mockSMSSettings(page: Page, options: { failLoad?: boolean; failSave?: boolean } = {}) {
  await page.context().addInitScript(() => localStorage.setItem("vocat_disclaimer_agreed_at", String(Date.now())));
  const state = { enabled: false, writes: [] as boolean[] };
  await page.route("**/api/**", async route => {
    const request = route.request();
    const path = new URL(request.url()).pathname;
    let data: unknown = {};
    let status = 200;
    if (path === "/api/auth/session") data = { authenticated: true, username: "admin", role: "Administrator", csrf_token: "mock-csrf" };
    else if (path === "/api/settings/preferences") data = { language: "zh" };
    else if (path === "/api/devices") data = { devices: [] };
    else if (path === "/api/extensions") data = [];
    else if (path === "/api/settings/tokens") data = { tokens: [] };
    else if (path === "/api/settings/security") data = { mode: "internal", allowed_cidrs: [], trust_proxy_headers: false };
    else if (path === "/api/settings/sso") status = 503;
    else if (path === "/api/settings/sms") {
      if (request.method() === "PUT") {
        const body = request.postDataJSON();
        state.writes.push(body.allow_china_destinations);
        if (options.failSave) status = 503;
        else state.enabled = body.allow_china_destinations;
      } else if (options.failLoad) status = 503;
      data = { auto_clear_modem_storage: true, allow_china_destinations: state.enabled };
    }
    await route.fulfill({
      status,
      contentType: "application/json",
      body: JSON.stringify(status === 200 ? { data } : { error: { code: "unavailable", message: "Synthetic unavailable" } }),
    });
  });
  return state;
}

test("destination switch saves both states and reloads the saved preference", async ({ page }) => {
  const state = await mockSMSSettings(page);
  await page.goto("/settings");
  const toggle = page.getByRole("switch", { name: "允许向 +86 发送短信", exact: true });
  await expect(toggle).toBeEnabled();
  await expect(toggle).toHaveAttribute("aria-checked", "false");
  await toggle.click();
  await expect(toggle).toHaveAttribute("aria-checked", "true");
  await page.reload();
  await expect(toggle).toBeEnabled();
  await expect(toggle).toHaveAttribute("aria-checked", "true");
  await toggle.click();
  await expect(toggle).toHaveAttribute("aria-checked", "false");
  expect(state.writes).toEqual([true, false]);
});

test("failed destination save keeps the last confirmed value", async ({ page }) => {
  const state = await mockSMSSettings(page, { failSave: true });
  await page.goto("/settings");
  const toggle = page.getByRole("switch", { name: "允许向 +86 发送短信", exact: true });
  await expect(toggle).toBeEnabled();
  await toggle.click();
  await expect.poll(() => state.writes.length).toBe(1);
  await expect(toggle).toBeEnabled();
  await expect(toggle).toHaveAttribute("aria-checked", "false");
  expect(state.enabled).toBe(false);
});

test("destination switch stays disabled if its initial settings cannot load", async ({ page }) => {
  const state = await mockSMSSettings(page, { failLoad: true });
  await page.goto("/settings");
  const toggle = page.getByRole("switch", { name: "允许向 +86 发送短信", exact: true });
  await expect(toggle).toBeVisible();
  await expect(toggle).toBeDisabled();
  expect(state.writes).toEqual([]);
});
