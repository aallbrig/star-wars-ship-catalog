import { expect, type Page, test } from "@playwright/test";

async function openMenuOnPhones(page: Page) {
  const menu = page.getByRole("button", { name: "Menu" });
  if (await menu.isVisible()) {
    await menu.click();
  }
}

// On phones the facet selects fold behind a Filters button.
async function openFiltersOnPhones(page: Page) {
  const toggle = page.getByRole("button", { name: /^Filters/ });
  if (
    (await toggle.isVisible()) &&
    (await toggle.getAttribute("aria-expanded")) === "false"
  ) {
    await toggle.click();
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
  await openFiltersOnPhones(page);
  const select = page.getByRole("combobox", { name: "Manufacturer" });
  await select.selectOption("kuat-drive-yards");
  await expect(
    page.getByRole("status", { name: "Showing 4 of 36 Starships" }),
  ).toBeVisible();
  await expect(page.getByRole("link", { name: "Executor" })).toBeVisible();
  await expect(
    page.getByRole("link", { name: "X-wing", exact: true }),
  ).toHaveCount(0);

  // A ship opens its own page; going back returns to the list as it was.
  await page.getByRole("link", { name: "Executor" }).click();
  await expect(page).toHaveURL(/\/ships\/15$/);
  await expect(
    page.getByRole("heading", { level: 1, name: "Executor" }),
  ).toBeVisible();
  await expect(
    page.getByRole("img", { name: /Executor is longer than/ }),
  ).toBeVisible();
  await page.getByRole("link", { name: "← Back to Starships" }).click();
  await expect(
    page.getByRole("status", { name: "Showing 4 of 36 Starships" }),
  ).toBeVisible();

  await openFiltersOnPhones(page);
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

test("search, facets and sort narrow and order the real catalog", async ({
  page,
}) => {
  await page.goto("/?sort=length&order=desc");
  await page.getByLabel(/email/i).fill("luke@rebellion.example");
  await page.getByLabel(/password/i).fill("usetheforce");
  await page.getByRole("button", { name: /login/i }).click();
  await expect(
    page.getByRole("status", { name: "Showing 36 of 36 Starships" }),
  ).toBeVisible();
  await expect(page.getByRole("rowheader").first()).toContainText("Death Star");

  await openFiltersOnPhones(page);
  await page
    .getByRole("combobox", { name: "Type" })
    .selectOption("capital-ship");
  await expect(
    page.getByRole("status", { name: "Showing 7 of 36 Starships" }),
  ).toBeVisible();
  // Counts follow the other filters: no capital ship is under 20 m.
  await expect(
    page.getByRole("option", { name: "Under 20 m (0)" }),
  ).toBeDisabled();
  await page.getByRole("combobox", { name: "Size" }).selectOption("over-10km");
  await expect(
    page.getByRole("status", { name: "Showing 2 of 36 Starships" }),
  ).toBeVisible();

  await page.getByRole("button", { name: "Clear filters" }).first().click();
  await page.getByRole("searchbox", { name: "Search" }).fill("x-wing");
  await expect(
    page.getByRole("status", { name: "Showing 1 of 36 Starships" }),
  ).toBeVisible();
  await expect(page).toHaveURL(/q=x-wing/);
  await expect(page).toHaveURL(/order=desc/);
});

test("a ship's page survives signing in and links back to the list", async ({
  page,
}) => {
  await page.goto("/ships/15");
  await page.getByLabel(/email/i).fill("luke@rebellion.example");
  await page.getByLabel(/password/i).fill("usetheforce");
  await page.getByRole("button", { name: /login/i }).click();
  await expect(page).toHaveURL(/\/ships\/15$/);
  await expect(
    page.getByRole("img", { name: "Executor", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("link", { name: /Wookieepedia · Executor/ }),
  ).toHaveAttribute("href", "https://starwars.fandom.com/wiki/Executor");
  await page.getByRole("button", { name: "All by Kuat Drive Yards" }).click();
  await expect(
    page.getByRole("status", { name: "Showing 4 of 36 Starships" }),
  ).toBeVisible();
});

test("the footer's flag link turns on 3D replicas for the open ship", async ({
  page,
}) => {
  await page.goto("/ships/12");
  await page.getByLabel(/email/i).fill("luke@rebellion.example");
  await page.getByLabel(/password/i).fill("usetheforce");
  await page.getByRole("button", { name: /login/i }).click();
  // The link is on the ship's page and in the footer.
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
