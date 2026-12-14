import type { Starship } from "../../api/generated";

export type Hull =
  "fighter" | "freighter" | "capital" | "cruiser" | "station" | "yacht" | "transport";

// A ship design derived only from a Starship's own data: no third-party art.
export interface Blueprint {
  hull: Hull;
  engines: number;
  // 0 (slow hyperdrive or unknown) to 1 (fastest): drives the engine glow.
  engineGlow: number;
  hullColor: string;
  accentColor: string;
  // Deterministic per Starship, for small shape variations.
  seed: number;
}

const HULL_RULES: readonly (readonly [RegExp, Hull])[] = [
  [/battlestation|station/, "station"],
  [/destroyer|dreadnought|capital|star cruiser/, "capital"],
  [/cruiser|corvette|frigate|assault ship|escort/, "cruiser"],
  [/starfighter|interceptor|fighter|patrol/, "fighter"],
  [/freighter/, "freighter"],
  [/yacht|barge|sailer|sloop/, "yacht"],
];

export function hullFor(starshipClass: string): Hull {
  const lower = starshipClass.toLowerCase();
  return HULL_RULES.find(([pattern]) => pattern.test(lower))?.[1] ?? "transport";
}

// FNV-1a: a small stable string hash.
export function hash(text: string): number {
  let h = 0x811c9dc5;
  for (let i = 0; i < text.length; i++) {
    h ^= text.charCodeAt(i);
    h = Math.imul(h, 0x01000193);
  }
  return h >>> 0;
}

function hsl(hue: number, saturation: number, lightness: number): string {
  return `hsl(${String(hue)}, ${String(saturation)}%, ${String(lightness)}%)`;
}

const ENGINE_RANGE: Record<Hull, readonly [number, number]> = {
  fighter: [1, 4],
  freighter: [1, 3],
  capital: [3, 6],
  cruiser: [2, 5],
  station: [0, 0],
  yacht: [1, 2],
  transport: [2, 4],
};

export function blueprintFor(starship: Starship): Blueprint {
  const hull = hullFor(starship.starshipClass);
  const seed = hash(starship.id + starship.name);
  const maker = starship.manufacturers[0]?.id ?? starship.manufacturerCredit;
  const hue = hash(maker) % 360;
  const [low, high] = ENGINE_RANGE[hull];
  const rating = starship.hyperdriveRating;
  return {
    hull,
    engines: low + (seed % (high - low + 1)),
    // Lower class ratings are faster: 0.5 glows brightest, 6 barely.
    engineGlow: rating === null || rating <= 0 ? 0 : Math.min(1, 0.5 / rating),
    hullColor: hsl(hue, 12, 62),
    accentColor: hsl(hue, 70, 55),
    seed,
  };
}

const X_WING_METERS = 12.5;

// "12.5 m · about 1 X-wing long", "120,000 m · 9,600 X-wings long".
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
