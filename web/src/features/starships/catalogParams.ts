import type { ListStarshipsApiArg } from "../../api/generated";

// The catalog's query-string parameters: what narrows the list and how it is ordered.

// The facets a reader narrows by, in the order offered, with their query-string names.
export const FACETS = [
  { param: "type", label: "Type", allLabel: "All types" },
  { param: "size", label: "Size", allLabel: "All sizes" },
  { param: "faction", label: "Faction", allLabel: "All factions" },
  { param: "manufacturer", label: "Manufacturer", allLabel: "All manufacturers" },
] as const;
export type FacetParam = (typeof FACETS)[number]["param"];

// Everything that narrows the list (not the order or the open ship), cleared together.
export const NO_FILTERS = { q: "", type: "", size: "", faction: "", manufacturer: "" };

export type SortKey = NonNullable<ListStarshipsApiArg["sort"]>;
export interface Sorting {
  by: SortKey;
  descending: boolean;
}

// Each ordering in words, ascending then descending. A lower hyperdrive rating is faster.
export const SORTS: Record<SortKey, readonly [string, string]> = {
  length: ["Smallest first", "Largest first"],
  name: ["Name, A–Z", "Name, Z–A"],
  crew: ["Fewest crew", "Most crew"],
  passengers: ["Fewest passengers", "Most passengers"],
  cost: ["Cheapest first", "Most expensive first"],
  hyperdrive: ["Fastest hyperdrive", "Slowest hyperdrive"],
};

export function isSortKey(value: string): value is SortKey {
  return Object.hasOwn(SORTS, value);
}

export function describeSort({ by, descending }: Sorting): string {
  return SORTS[by][descending ? 1 : 0];
}

// The order the URL asks for; smallest first when it names none (or one the API lacks).
export function sortFromUrl(sort: string, order: string): Sorting {
  const by: SortKey = isSortKey(sort) ? sort : "length";
  return { by, descending: order === "desc" };
}
