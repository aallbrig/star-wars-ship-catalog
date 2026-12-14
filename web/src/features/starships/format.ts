import type { Range } from "../../api/generated";

const UNKNOWN = "—";
const integer = new Intl.NumberFormat("en-US", { maximumFractionDigits: 0 });
const decimal = new Intl.NumberFormat("en-US", { maximumFractionDigits: 2 });

export function formatCount(value: number | null): string {
  return value === null ? UNKNOWN : integer.format(value);
}

export function formatMeasure(value: number | null): string {
  return value === null ? UNKNOWN : decimal.format(value);
}

export function formatRange(range: Range | null): string {
  if (range === null) {
    return UNKNOWN;
  }
  if (range.min === range.max) {
    return integer.format(range.min);
  }
  return `${integer.format(range.min)}–${integer.format(range.max)}`;
}
