import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { afterEach, describe, expect, it } from "vitest";
import type { Starship } from "../../api/generated";
import { starship } from "../../test/fixtures";
import { renderWithStore } from "../../test/render";
import { server } from "../../test/server";
import { StarshipsPage } from "./StarshipsPage";

const kuat = { id: "kuat-drive-yards", name: "Kuat Drive Yards" };
const incom = { id: "incom-corporation", name: "Incom Corporation" };
const fleet: Starship[] = [
  starship({ id: "15", name: "Executor", manufacturers: [kuat], manufacturerCredit: kuat.name }),
  starship({ id: "12", name: "X-wing", manufacturers: [incom], manufacturerCredit: incom.name }),
  starship({
    id: "3",
    name: "Star Destroyer",
    manufacturers: [kuat],
    manufacturerCredit: kuat.name,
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
    http.get("*/api/starships", ({ request }) => {
      const id = new URL(request.url).searchParams.get("manufacturer");
      const items =
        id === null ? fleet : fleet.filter((s) => s.manufacturers.some((m) => m.id === id));
      return HttpResponse.json({ items, total: fleet.length });
    }),
  );
}

function rowNames() {
  return within(screen.getByRole("table"))
    .getAllByRole("rowheader")
    .map((cell) => cell.textContent);
}

afterEach(() => {
  window.history.replaceState(null, "", "/");
});

describe("StarshipsPage", () => {
  it("lists every Starship when no Manufacturer is selected", async () => {
    serveCatalog();
    renderWithStore(<StarshipsPage />);

    await screen.findByText("Showing 3 of 3 Starships");
    expect(rowNames()).toEqual(["Executor", "X-wing", "Star Destroyer"]);
    expect(screen.getByRole("combobox", { name: "Manufacturer" })).toHaveValue("");
  });

  it("narrows the table to the selected Manufacturer and back to all", async () => {
    serveCatalog();
    const user = userEvent.setup();
    renderWithStore(<StarshipsPage />);
    const select = await screen.findByRole("combobox", { name: "Manufacturer" });
    await screen.findByRole("option", { name: "Kuat Drive Yards (2)" });

    await user.selectOptions(select, "kuat-drive-yards");
    await screen.findByText("Showing 2 of 3 Starships");
    expect(rowNames()).toEqual(["Executor", "Star Destroyer"]);
    expect(window.location.search).toBe("?manufacturer=kuat-drive-yards");

    await user.selectOptions(select, "");
    await screen.findByText("Showing 3 of 3 Starships");
    expect(window.location.search).toBe("");
  });

  it("starts from the Manufacturer in the URL", async () => {
    window.history.replaceState(null, "", "/?manufacturer=incom-corporation");
    serveCatalog();
    renderWithStore(<StarshipsPage />);

    await screen.findByText("Showing 1 of 3 Starships");
    expect(rowNames()).toEqual(["X-wing"]);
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
