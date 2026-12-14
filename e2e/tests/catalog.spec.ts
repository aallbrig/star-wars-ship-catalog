import { expect, test } from "@playwright/test";

test("sign in, browse, filter by Manufacturer, inspect a ship, sign out", async ({
  page,
}) => {
  await page.goto("/");

  // Unauthenticated: the gateway sends us to the identity provider.
  await expect(page).toHaveURL(/\/dex\/auth/);
  await page.getByLabel(/email/i).fill("luke@rebellion.example");
  await page.getByLabel(/password/i).fill("usetheforce");
  await page.getByRole("button", { name: /login/i }).click();

  // Back in the app, every Starship is listed.
  await expect(
    page.getByRole("status", { name: "Showing 36 of 36 Starships" }),
  ).toBeVisible();
  await expect(page.getByRole("table")).toBeVisible();
  // The signed-in user (the name is hidden on narrow screens; sign-out is always there).
  await expect(page.getByTitle("luke@rebellion.example")).toHaveText(
    "Luke Skywalker",
  );
  await expect(page.getByRole("button", { name: /sign out/i })).toBeVisible();

  // Choosing a Manufacturer narrows the table; choosing none shows all again.
  const select = page.getByRole("combobox", { name: "Manufacturer" });
  await select.selectOption("kuat-drive-yards");
  await expect(
    page.getByRole("status", { name: "Showing 4 of 36 Starships" }),
  ).toBeVisible();
  await expect(page.getByRole("button", { name: "Executor" })).toBeVisible();
  await expect(
    page.getByRole("button", { name: "X-wing", exact: true }),
  ).toHaveCount(0);

  // A ship opens in the detail sheet.
  await page.getByRole("button", { name: "Executor" }).click();
  await expect(page.getByRole("dialog", { name: "Executor" })).toBeVisible();
  await page.getByRole("button", { name: "Close" }).click();

  await select.selectOption("");
  await expect(
    page.getByRole("status", { name: "Showing 36 of 36 Starships" }),
  ).toBeVisible();

  // Signing out ends the session: the next visit asks to sign in again.
  await page.getByRole("button", { name: /sign out/i }).click();
  await page.goto("/");
  await expect(page).toHaveURL(/\/dex\/auth/);
});

test("the API refuses unauthenticated requests with JSON", async ({
  request,
}) => {
  const response = await request.get("/api/starships", { maxRedirects: 0 });
  expect(response.status()).toBe(401);
  expect(response.headers()["content-type"]).toContain(
    "application/problem+json",
  );
});
