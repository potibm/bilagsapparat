import path from "node:path";
import { fileURLToPath } from "node:url";
import { test, expect, devices, type Page } from "@playwright/test";
import { createSampleData } from "./sampleData";

/**
 * Screenshots for the README. They are written to frontend/docs-screenshots/; `mise run docs:screenshots`
 * takes them and copies them to docs/screenshots/.
 */
const OUTPUT_DIR = path.resolve(
  path.dirname(fileURLToPath(import.meta.url)),
  "../docs-screenshots",
);

const RECEIPT = `<body style="margin:0;width:420px;padding:28px;font:15px/1.7 monospace;background:#fff">
  <h2 style="text-align:center;margin:0">HARDWARE STORE WEST</h2>
  <p style="text-align:center;margin:0 0 16px">12 Example Road · 12345 Exampletown</p>
  <table style="width:100%">
    <tr><td>Cable ties 200 pcs</td><td align="right">9.90</td></tr>
    <tr><td>Gaffer tape, 4 rolls</td><td align="right">35.96</td></tr>
    <tr><td>Extension cord 10 m, 2x</td><td align="right">41.01</td></tr>
    <tr><td colspan="2"><hr></td></tr>
    <tr><td><b>TOTAL EUR</b></td><td align="right"><b>86.87</b></td></tr>
    <tr><td>incl. 19% VAT</td><td align="right">13.87</td></tr>
  </table>
  <p style="text-align:center">Receipt HW-2041 · paid by debit card</p>
</body>`;

let data: Awaited<ReturnType<typeof createSampleData>>;
let receipt: Buffer;

test.beforeAll(async ({ browser, playwright }) => {
  const page = await browser.newPage({
    viewport: { width: 420, height: 420 },
  });
  await page.setContent(RECEIPT);
  receipt = await page.screenshot({ fullPage: true });
  await page.close();

  const request = await playwright.request.newContext({
    baseURL: "http://localhost:4100",
  });
  data = await createSampleData(request, receipt);
  await request.dispose();
});

const shoot = async (page: Page, name: string) => {
  // Data and fonts must be there, otherwise the pictures differ from run to run.
  await page.waitForLoadState("networkidle");
  await page.evaluate(() => document.fonts.ready);
  await page.screenshot({
    path: path.join(OUTPUT_DIR, name),
    animations: "disabled",
    caret: "hide",
  });
};

test("event budget", async ({ page }) => {
  const filter = encodeURIComponent(
    JSON.stringify({ event_id: data.closingEvent }),
  );
  await page.goto(`/event-budget-items?filter=${filter}`);
  await expect(page.getByRole("row").nth(5)).toBeVisible();
  await shoot(page, "budget.png");
});

test("expense in review", async ({ page }) => {
  await page.goto(`/expenses/${data.reviewExpense}`);
  await expect(page.getByRole("img").first()).toBeVisible();
  await shoot(page, "expense.png");
});

test("closing", async ({ page }) => {
  await page.goto(`/events/${data.closingEvent}/closing`);
  await expect(page.getByText("Presale tickets")).toBeVisible();
  await shoot(page, "closing.png");
});

test("statistics", async ({ page }) => {
  await page.goto("/statistics");
  await expect(page.locator(".recharts-surface").first()).toBeVisible();
  await shoot(page, "statistics.png");
});

test.describe("on a phone", () => {
  // Only the screen of the device: the browser stays the one of the config.
  const { viewport, userAgent, isMobile, hasTouch } = devices["Pixel 7"];
  test.use({ viewport, userAgent, isMobile, hasTouch });

  test("quick capture", async ({ page }) => {
    await page.goto("/quick");
    await page.locator('input[type="file"]').setInputFiles({
      name: "receipt.png",
      mimeType: "image/png",
      buffer: receipt,
    });
    await page.getByLabel(/amount/i).fill("86.87");
    await page.getByRole("combobox").fill("Misc (Venue)");
    await page.getByRole("option", { name: "Misc (Venue)" }).click();
    await page.locator("body").click({ position: { x: 1, y: 300 } });
    // Amount, item and receipt are enough to save it.
    await expect(page.getByRole("button", { name: /save/i })).toBeEnabled();
    await shoot(page, "quick.png");
  });
});
