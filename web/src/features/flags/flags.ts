import { useSyncExternalStore } from "react";

// Front-end feature flags: no service, just the browser. A flag is off until turned on by a link
// (?flags=ship-replicas, or ?flags=-ship-replicas to turn it off), which is remembered here.
const FLAGS = {
  "ship-replicas": "Interactive 3D replicas of Starships, where one exists",
} as const;

export type FlagId = keyof typeof FLAGS;

const STORAGE_KEY = "starship-catalog.flags";
const CHANGED = "flags-changed";

function isFlag(id: string): id is FlagId {
  return Object.hasOwn(FLAGS, id);
}

function read(): ReadonlySet<FlagId> {
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY) ?? "";
    return new Set(raw.split(",").filter(isFlag));
  } catch {
    return new Set();
  }
}

function write(on: ReadonlySet<FlagId>) {
  try {
    window.localStorage.setItem(STORAGE_KEY, [...on].join(","));
  } catch {
    // Private mode without storage: the flag lasts for this page only.
  }
  window.dispatchEvent(new Event(CHANGED));
}

export function setFlag(id: FlagId, enabled: boolean) {
  const on = new Set(read());
  if (enabled) {
    on.add(id);
  } else {
    on.delete(id);
  }
  write(on);
}

// Applies and then removes a ?flags= parameter, so the address bar stays clean.
export function applyFlagsFromUrl() {
  const url = new URL(window.location.href);
  const param = url.searchParams.get("flags");
  if (param === null) {
    return;
  }
  const on = new Set(read());
  for (const token of param.split(",")) {
    const id = token.replace(/^-/, "");
    if (isFlag(id)) {
      if (token.startsWith("-")) {
        on.delete(id);
      } else {
        on.add(id);
      }
    }
  }
  write(on);
  url.searchParams.delete("flags");
  window.history.replaceState(null, "", url);
}

// A link to this page with the flag switched, shareable as it is.
export function flagHref(id: FlagId, enabled: boolean): string {
  const url = new URL(window.location.href);
  url.searchParams.set("flags", enabled ? id : `-${id}`);
  return `${url.pathname}${url.search}`;
}

function subscribe(onChange: () => void) {
  window.addEventListener(CHANGED, onChange);
  window.addEventListener("storage", onChange);
  return () => {
    window.removeEventListener(CHANGED, onChange);
    window.removeEventListener("storage", onChange);
  };
}

export function useFlag(id: FlagId): boolean {
  return useSyncExternalStore(subscribe, () => read().has(id));
}
