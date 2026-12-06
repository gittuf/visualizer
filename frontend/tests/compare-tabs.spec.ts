import { expect, test, type Page } from "@playwright/test";

const baseVersion =
  "c3d4e5 • Jun 1 • Installation / dependency error with Webui already installed.";
const firstCompareVersion =
  "0a1b2c • Jun 8 • Policy graph fails to refresh after reconnect.";
const secondCompareVersion =
  "e5f6a7 • Jun 2 • Installation / dependency error with Webui already installed.";
const firstTabLabel = "Compare c3d4e5 vs 0a1b2c";
const secondTabLabel = "Compare c3d4e5 vs e5f6a7";

async function generateComparison(page: Page) {
  const compareButtons = page.getByRole("button", {
    name: "Compare",
    exact: true,
  });
  // The navigation item precedes the action in the comparison detail panel.
  await expect(compareButtons).toHaveCount(2);
  await compareButtons.nth(1).click();
}

async function selectSecondComparison(page: Page) {
  await page.getByRole("button", { name: firstCompareVersion, exact: true }).click();
  await page.getByRole("button", { name: secondCompareVersion, exact: true }).click();
}

async function expectComparison(page: Page, compareVersion: string) {
  await expect(page.getByText(`Base version: ${baseVersion}`, { exact: true })).toBeVisible();
  await expect(page.getByText(`Compare version: ${compareVersion}`, { exact: true })).toBeAttached();
}

test.beforeEach(async ({ page }) => {
  await page.goto("/");
  await page.getByRole("button", { name: "Try Demo", exact: true }).click();
  await page.getByRole("navigation").getByRole("button", { name: "Compare", exact: true }).click();
  await generateComparison(page);
  await expect(page.getByRole("heading", { name: firstTabLabel, exact: true })).toBeVisible();
});

test("editing the next comparison does not clear the generated canvas", async ({ page }) => {
  await selectSecondComparison(page);

  await expectComparison(page, firstCompareVersion);
});

test("each comparison tab retains its generated versions and graph", async ({ page }) => {
  await selectSecondComparison(page);
  await generateComparison(page);
  await expectComparison(page, secondCompareVersion);

  await page.getByRole("button", { name: firstTabLabel, exact: true }).click();
  await expect(page.getByRole("heading", { name: firstTabLabel, exact: true })).toBeVisible();
  await expectComparison(page, firstCompareVersion);
  await expect(page.getByRole("button", { name: firstCompareVersion, exact: true })).toBeVisible();
  await expect(page.getByText("Requires: 3 approvals", { exact: true })).toBeAttached();

  await page.getByRole("button", { name: secondTabLabel, exact: true }).click();
  await expectComparison(page, secondCompareVersion);
  await expect(page.getByRole("button", { name: secondCompareVersion, exact: true })).toBeVisible();
  await expect(page.getByText("Requires: 3 approvals", { exact: true })).not.toBeAttached();
});

test("closing the active comparison restores the previous comparison", async ({ page }) => {
  await selectSecondComparison(page);
  await generateComparison(page);
  await page.getByRole("button", { name: `Delete ${secondTabLabel}`, exact: true }).click();

  await expect(page.getByRole("heading", { name: firstTabLabel, exact: true })).toBeVisible();
  await expectComparison(page, firstCompareVersion);
  await expect(page.getByRole("button", { name: firstCompareVersion, exact: true })).toBeVisible();
});
