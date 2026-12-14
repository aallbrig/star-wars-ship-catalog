import { describe, expect, it } from "vitest";
import { formatCount, formatLength, formatMeasure, formatRange, scaleLabel } from "./format";

describe("format", () => {
  it("shows unknown values as an em dash", () => {
    expect(formatCount(null)).toBe("—");
    expect(formatMeasure(null)).toBe("—");
    expect(formatRange(null)).toBe("—");
    expect(formatLength(null)).toBe("—");
  });

  it("gives a length its unit", () => {
    expect(formatLength(120000)).toBe("120,000 m");
  });

  it("groups thousands and keeps up to two decimals", () => {
    expect(formatCount(1_000_000_000_000)).toBe("1,000,000,000,000");
    expect(formatMeasure(34.37)).toBe("34.37");
    expect(formatMeasure(120000)).toBe("120,000");
  });

  it("shows a span with an en dash and a single value plainly", () => {
    expect(formatRange({ min: 30, max: 165 })).toBe("30–165");
    expect(formatRange({ min: 4, max: 4 })).toBe("4");
  });
});

describe("scaleLabel", () => {
  it("compares lengths to an X-wing", () => {
    expect(scaleLabel(12.5)).toBe("12.5 m · about one X-wing long");
    expect(scaleLabel(120000)).toBe("120,000 m · 9,600 X-wings long");
    expect(scaleLabel(null)).toBe("Length unknown");
  });
});
