import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { starship } from "../../test/fixtures";
import { ScaleStrip } from "./ScaleStrip";

const fleet = [
  starship({ id: "12", name: "X-wing", lengthMeters: 12.5 }),
  starship({ id: "10", name: "Millennium Falcon", lengthMeters: 34.37 }),
  starship({ id: "3", name: "Star Destroyer", lengthMeters: 1600 }),
  starship({ id: "9", name: "Death Star", lengthMeters: 120000 }),
  starship({ id: "99", name: "Mystery", lengthMeters: null }),
];

describe("ScaleStrip", () => {
  it("places the ship among the measured fleet", () => {
    render(<ScaleStrip starship={fleet[2] ?? starship()} fleet={fleet} />);
    expect(
      screen.getByRole("img", { name: "Star Destroyer is longer than 2 of 4 Starships" }),
    ).toBeInTheDocument();
    expect(screen.getByText("Death Star")).toBeInTheDocument();
  });

  it("renders nothing for a ship of unknown length", () => {
    const { container } = render(<ScaleStrip starship={fleet[4] ?? starship()} fleet={fleet} />);
    expect(container).toBeEmptyDOMElement();
  });
});
