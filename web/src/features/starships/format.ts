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

// A length with its unit, for places without a "(m)" column header.
export function formatLength(meters: number | null): string {
  return meters === null ? UNKNOWN : `${decimal.format(meters)} m`;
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

const X_WING_METERS = 12.5;

// A length as meters and in X-wings, the fleet's most familiar yardstick.
export function scaleLabel(lengthMeters: number | null): string {
  if (lengthMeters === null) {
    return "Length unknown";
  }
  const meters = new Intl.NumberFormat("en-US", { maximumFractionDigits: 2 }).format(lengthMeters);
  const ratio = lengthMeters / X_WING_METERS;
  if (ratio < 1.5) {
    return `${meters} m · about one X-wing long`;
  }
  const times = new Intl.NumberFormat("en-US", { maximumFractionDigits: 0 }).format(ratio);
  return `${meters} m · ${times} X-wings long`;
}

const compact = new Intl.NumberFormat("en-US", { notation: "compact", maximumFractionDigits: 1 });

// A short credit amount for tight spaces, e.g. 1.1B.
export function formatCompact(value: number | null): string {
  return value === null ? UNKNOWN : compact.format(value);
}
