import { beforeEach, describe, expect, it } from "vitest";
import { applyFlagsFromUrl, flagHref, setFlag } from "./flags";

function isOn(): boolean {
  return (window.localStorage.getItem("starship-catalog.flags") ?? "")
    .split(",")
    .includes("ship-replicas");
}

describe("feature flags", () => {
  beforeEach(() => {
    window.localStorage.clear();
    window.history.replaceState(null, "", "/ships/12");
  });

  it("turns on from a link, remembers it and cleans the address", () => {
    window.history.replaceState(null, "", "/ships/12?flags=ship-replicas");
    applyFlagsFromUrl();
    expect(isOn()).toBe(true);
    expect(window.location.pathname + window.location.search).toBe("/ships/12");
  });

  it("turns off with a minus and ignores unknown flags", () => {
    setFlag("ship-replicas", true);
    window.history.replaceState(null, "", "/?flags=-ship-replicas,warp-drive");
    applyFlagsFromUrl();
    expect(isOn()).toBe(false);
    expect(window.localStorage.getItem("starship-catalog.flags")).toBe("");
  });

  it("builds shareable links that keep the page", () => {
    expect(flagHref("ship-replicas", true)).toBe("/ships/12?flags=ship-replicas");
    expect(flagHref("ship-replicas", false)).toBe("/ships/12?flags=-ship-replicas");
  });
});
