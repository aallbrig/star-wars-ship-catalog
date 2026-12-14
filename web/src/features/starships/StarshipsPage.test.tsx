import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { Starship } from "../../api/generated";
import { starship } from "../../test/fixtures";
import { renderWithStore } from "../../test/render";
import { server } from "../../test/server";
import { StarshipsPage } from "./StarshipsPage";

const kuat = { id: "kuat-drive-yards", name: "Kuat Drive Yards" };
const incom = { id: "incom-corporation", name: "Incom Corporation" };
const empire = { id: "galactic-empire", name: "Galactic Empire" };
const rebels = { id: "rebel-alliance", name: "Rebel Alliance" };
const fleet: Starship[] = [
  starship({
    id: "15",
    name: "Executor",
    manufacturers: [kuat],
    manufacturerCredit: kuat.name,
    factions: [empire],
  }),
  starship({
    id: "12",
    name: "X-wing",
    manufacturers: [incom],
    manufacturerCredit: incom.name,
    factions: [rebels],
  }),
  starship({
    id: "3",
    name: "Star Destroyer",
    manufacturers: [kuat],
    manufacturerCredit: kuat.name,
    factions: [empire, rebels],
  }),
];

function serveCatalog() {
  server.use(
    http.get("*/api/manufacturers", () =>
      HttpResponse.json({
        items: [
          { ...incom, starshipCount: 1 },
          { ...kuat, starshipCount: 2 },
        ],
      }),
    ),
    http.get("*/api/factions", () =>
      HttpResponse.json({
        items: [
          { ...empire, starshipCount: 2 },
          { ...rebels, starshipCount: 2 },
        ],
      }),
    ),
    http.get("*/api/starships", ({ request }) => {
      const params = new URL(request.url).searchParams;
      const manufacturer = params.get("manufacturer");
      const faction = params.get("faction");
      const items = fleet.filter(
        (s) =>
          (manufacturer === null || s.manufacturers.some((m) => m.id === manufacturer)) &&
          (faction === null || s.factions.some((f) => f.id === faction)),
      );
      return HttpResponse.json({ items, total: fleet.length });
    }),
  );
}

function rowNames() {
  return within(screen.getByRole("table"))
    .getAllByRole("rowheader")
    .map((cell) => within(cell).getByRole("button").textContent);
}

// Rows leaving the table animate out, so wait for the settled list.
async function expectRows(names: string[]) {
  await waitFor(() => {
    expect(rowNames()).toEqual(names);
  });
}

afterEach(() => {
  window.history.replaceState(null, "", "/");
});

describe("StarshipsPage", () => {
  it("lists every Starship when no Manufacturer is selected", async () => {
    serveCatalog();
    renderWithStore(<StarshipsPage />);

    await screen.findByRole("status", { name: "Showing 3 of 3 Starships" });
    await expectRows(["Executor", "X-wing", "Star Destroyer"]);
    expect(screen.getByRole("combobox", { name: "Manufacturer" })).toHaveValue("");
  });

  it("narrows the table to the selected Manufacturer and back to all", async () => {
    serveCatalog();
    const user = userEvent.setup();
    renderWithStore(<StarshipsPage />);
    const select = await screen.findByRole("combobox", { name: "Manufacturer" });
    await screen.findByRole("option", { name: "Kuat Drive Yards (2)" });

    await user.selectOptions(select, "kuat-drive-yards");
    await screen.findByRole("status", { name: "Showing 2 of 3 Starships" });
    await expectRows(["Executor", "Star Destroyer"]);
    expect(window.location.search).toBe("?manufacturer=kuat-drive-yards");

    await user.selectOptions(select, "");
    await screen.findByRole("status", { name: "Showing 3 of 3 Starships" });
    expect(window.location.search).toBe("");
  });

  it("combines Manufacturer and Faction, explains no match, and clears both", async () => {
    serveCatalog();
    const user = userEvent.setup();
    renderWithStore(<StarshipsPage />);
    const factionSelect = await screen.findByRole("combobox", { name: "Faction" });
    await screen.findByRole("option", { name: "Galactic Empire (2)" });

    await user.selectOptions(factionSelect, "galactic-empire");
    await screen.findByRole("status", { name: "Showing 2 of 3 Starships" });
    await expectRows(["Executor", "Star Destroyer"]);

    await user.selectOptions(
      screen.getByRole("combobox", { name: "Manufacturer" }),
      "incom-corporation",
    );
    await screen.findByRole("status", { name: "Showing 0 of 3 Starships" });
    expect(screen.getByText("No Starships match these filters.")).toBeInTheDocument();
    expect(window.location.search).toBe("?faction=galactic-empire&manufacturer=incom-corporation");

    await user.click(screen.getAllByRole("button", { name: "Clear filters" })[0] ?? factionSelect);
    await screen.findByRole("status", { name: "Showing 3 of 3 Starships" });
    expect(window.location.search).toBe("");
  });

  it("starts from the Manufacturer in the URL", async () => {
    window.history.replaceState(null, "", "/?manufacturer=incom-corporation");
    serveCatalog();
    renderWithStore(<StarshipsPage />);

    await screen.findByRole("status", { name: "Showing 1 of 3 Starships" });
    await expectRows(["X-wing"]);
  });

  it("opens a Starship's detail sheet and filters by one of its Manufacturers", async () => {
    serveCatalog();
    const user = userEvent.setup();
    renderWithStore(<StarshipsPage />);
    await user.click(await screen.findByRole("button", { name: "Executor" }));

    const sheet = await screen.findByRole("dialog", { name: "Executor" });
    expect(window.location.search).toBe("?ship=15");
    expect(within(sheet).getByText("34.37 m · 3 X-wings long")).toBeInTheDocument();

    await user.click(within(sheet).getByRole("button", { name: "All by Kuat Drive Yards" }));
    await screen.findByRole("status", { name: "Showing 2 of 3 Starships" });
    expect(window.location.search).toBe("?manufacturer=kuat-drive-yards");
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    });
  });

  it("closes the sheet with Escape", async () => {
    window.history.replaceState(null, "", "/?ship=12");
    serveCatalog();
    const user = userEvent.setup();
    renderWithStore(<StarshipsPage />);
    await screen.findByRole("dialog", { name: "X-wing" });

    await user.keyboard("{Escape}");
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    });
    expect(window.location.search).toBe("");
  });

  it("docks the ship beside the table on wide screens", async () => {
    const wide = vi.spyOn(window, "matchMedia").mockImplementation((query: string) =>
      Object.assign(new EventTarget(), {
        matches: query.includes("1200px"),
        media: query,
        onchange: null,
        addListener: () => undefined,
        removeListener: () => undefined,
      }),
    );
    try {
      serveCatalog();
      const user = userEvent.setup();
      renderWithStore(<StarshipsPage />);
      expect(await screen.findByText("Pick a Starship")).toBeInTheDocument();

      await user.click(await screen.findByRole("button", { name: "X-wing" }));
      expect(await screen.findByRole("region", { name: "X-wing" })).toBeInTheDocument();
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    } finally {
      wide.mockRestore();
    }
  });

  it("explains when the catalog cannot be loaded", async () => {
    server.use(
      http.get("*/api/manufacturers", () => HttpResponse.json({ items: [] })),
      http.get("*/api/starships", () =>
        HttpResponse.json({ title: "Internal Server Error", status: 500 }, { status: 500 }),
      ),
    );
    renderWithStore(<StarshipsPage />);

    expect(await screen.findByRole("alert")).toHaveTextContent("could not be loaded");
  });
});
