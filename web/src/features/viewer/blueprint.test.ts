import { describe, expect, it } from "vitest";
import { starship } from "../../test/fixtures";
import { blueprintFor, hash, hullFor, scaleLabel } from "./blueprint";

describe("hullFor", () => {
  it.each([
    ["Deep space mobile battlestation", "station"],
    ["Star destroyer", "capital"],
    ["Star dreadnought", "capital"],
    ["Corvette", "cruiser"],
    ["Starfighter", "fighter"],
    ["Assault starfighter", "fighter"],
    ["Light freighter", "freighter"],
    ["Yacht", "yacht"],
    ["Diplomatic barge", "yacht"],
    ["Armed government transport", "transport"],
    ["Something new", "transport"],
  ])("%s is a %s", (starshipClass, hull) => {
    expect(hullFor(starshipClass)).toBe(hull);
  });
});

describe("blueprintFor", () => {
  it("is deterministic for a Starship", () => {
    expect(blueprintFor(starship())).toEqual(blueprintFor(starship()));
  });

  it("colours ships by their first Manufacturer", () => {
    const a = blueprintFor(starship({ id: "1", name: "A" }));
    const b = blueprintFor(starship({ id: "2", name: "B" }));
    expect(a.hullColor).toBe(b.hullColor);
  });

  it("glows brighter for faster hyperdrives and not at all when unknown", () => {
    const fast = blueprintFor(starship({ hyperdriveRating: 0.5 }));
    const slow = blueprintFor(starship({ hyperdriveRating: 4 }));
    const none = blueprintFor(starship({ hyperdriveRating: null }));
    expect(fast.engineGlow).toBe(1);
    expect(slow.engineGlow).toBeLessThan(fast.engineGlow);
    expect(none.engineGlow).toBe(0);
  });

  it("keeps engine counts within the hull's range", () => {
    for (let id = 0; id < 50; id++) {
      const { engines } = blueprintFor(starship({ id: String(id), starshipClass: "Starfighter" }));
      expect(engines).toBeGreaterThanOrEqual(1);
      expect(engines).toBeLessThanOrEqual(4);
    }
  });
});

describe("scaleLabel", () => {
  it("compares lengths to an X-wing", () => {
    expect(scaleLabel(12.5)).toBe("12.5 m · about one X-wing long");
    expect(scaleLabel(120000)).toBe("120,000 m · 9,600 X-wings long");
    expect(scaleLabel(null)).toBe("Length unknown");
  });

  it("hashes stably", () => {
    expect(hash("kuat-drive-yards")).toBe(hash("kuat-drive-yards"));
    expect(hash("a")).not.toBe(hash("b"));
  });
});
