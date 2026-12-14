import { expect, type Page, test } from "@playwright/test";

async function openMenuOnPhones(page: Page) {
  const menu = page.getByRole("button", { name: "Menu" });
  if (await menu.isVisible()) {
    await menu.click();
  }
}

async function closeMenuOnPhones(page: Page) {
  if (await page.getByRole("button", { name: "Menu" }).isVisible()) {
    await page.keyboard.press("Escape");
  }
}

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
  // The signed-in user: in the navbar, or on phones behind the menu button.
  await openMenuOnPhones(page);
  await expect(
    page.getByTitle("luke@rebellion.example").filter({ visible: true }),
  ).toHaveText("Luke Skywalker");
  await expect(
    page.getByRole("button", { name: /sign out/i }).filter({ visible: true }),
  ).toBeVisible();
  await closeMenuOnPhones(page);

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

  // A ship opens: docked beside the table on wide screens, a sheet on phones.
  await page.getByRole("button", { name: "Executor" }).click();
  const detail = page
    .getByRole("dialog", { name: "Executor" })
    .or(page.getByRole("region", { name: "Executor" }));
  await expect(detail).toBeVisible();
  await expect(
    page.getByRole("img", { name: /Executor is longer than/ }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Close" }).click();
  await expect(detail).toBeHidden();

  await select.selectOption("");
  await expect(
    page.getByRole("status", { name: "Showing 36 of 36 Starships" }),
  ).toBeVisible();

  // Signing out ends the session: the next visit asks to sign in again.
  await openMenuOnPhones(page);
  await page
    .getByRole("button", { name: /sign out/i })
    .filter({ visible: true })
    .click();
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

test("a deep link survives signing in", async ({ page }) => {
  await page.goto("/?manufacturer=kuat-drive-yards&ship=15");
  await page.getByLabel(/email/i).fill("luke@rebellion.example");
  await page.getByLabel(/password/i).fill("usetheforce");
  await page.getByRole("button", { name: /login/i }).click();
  await expect(
    page.getByRole("status", { name: "Showing 4 of 36 Starships" }),
  ).toBeVisible();
  await expect(
    page.getByRole("img", { name: "Executor", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("link", { name: /Wookieepedia · Executor/ }),
  ).toHaveAttribute("href", "https://starwars.fandom.com/wiki/Executor");
});

test("the footer's flag link turns on 3D replicas for the open ship", async ({
  page,
}) => {
  await page.goto("/?ship=12");
  await page.getByLabel(/email/i).fill("luke@rebellion.example");
  await page.getByLabel(/password/i).fill("usetheforce");
  await page.getByRole("button", { name: /login/i }).click();
  // The link is in the ship's details (first; a phone's sheet covers the footer) and the footer.
  await page
    .getByRole("link", { name: "View the X-wing in 3D (beta)" })
    .filter({ visible: true })
    .first()
    .click();
  await expect(
    page.getByRole("img", { name: "3D replica of the X-wing" }),
  ).toBeVisible();
  await expect(
    page.getByRole("link", { name: /by Ross B \(CC-BY 3\.0\)/ }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Picture" }).click();
  await expect(
    page.getByRole("img", { name: "X-wing", exact: true }),
  ).toBeVisible();
  await page
    .getByRole("link", { name: "Turn off 3D replicas" })
    .filter({ visible: true })
    .first()
    .click();
  await expect(page.getByRole("button", { name: "Picture" })).toHaveCount(0);
});
