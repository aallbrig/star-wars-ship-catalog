import { type Browser, devices, type Page, test } from "@playwright/test";

// The README's screenshots. Wookieepedia's pictures are left out (blocked, so ships show their
// initial instead): the repo never redistributes them. The 3D replicas shown are CC-BY or ours.
const out = (name: string) => `../docs/screenshots/${name}.png`;

async function signIn(
  browser: Browser,
  phone: boolean,
  shoot?: string,
): Promise<Page> {
  const context = await browser.newContext(
    phone
      ? { ...devices["Pixel 7"], deviceScaleFactor: 2 }
      : { viewport: { width: 1280, height: 800 } },
  );
  const page = await context.newPage();
  await page.route("**/api/starships/*/picture", (route) => route.abort());
  await page.goto("/?flags=ship-replicas");
  await page.getByLabel(/email/i).fill("luke@rebellion.example");
  await page.getByLabel(/password/i).fill("usetheforce");
  if (shoot !== undefined) {
    await page.screenshot({ path: out(shoot) });
  }
  await page.getByRole("button", { name: /login/i }).click();
  await page.getByRole("table").waitFor();
  return page;
}

async function settle(page: Page, path: string) {
  await page.goto(path);
  await page.getByRole("heading", { level: 1 }).waitFor();
  // Counts animate and replicas load lazily; let both finish.
  await page.waitForTimeout(3000);
}

test("desktop", async ({ browser }) => {
  const page = await signIn(browser, false, "sign-in");
  await settle(page, "/");
  await page.screenshot({ path: out("catalog") });
  await settle(
    page,
    "/?type=capital-ship&faction=galactic-empire&sort=length&order=desc",
  );
  await page.screenshot({ path: out("filtered") });
  await settle(page, "/ships/12");
  await page.screenshot({ path: out("ship") });
});

test("phone", async ({ browser }) => {
  const page = await signIn(browser, true);
  await settle(page, "/?sort=length&order=desc");
  await page.screenshot({ path: out("phone-catalog") });
  await settle(page, "/ships/13");
  await page.screenshot({ path: out("phone-ship") });
});
