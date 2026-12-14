import { useSyncExternalStore } from "react";

function subscribe(onChange: () => void) {
  window.addEventListener("popstate", onChange);
  return () => {
    window.removeEventListener("popstate", onChange);
  };
}

// The app's two pages: the catalog at / and one Starship at /ships/{id}.
export function shipPath(id: string): string {
  return `/ships/${encodeURIComponent(id)}`;
}

// The Starship id when the URL is a ship's page, else "".
export function useShipId(): string {
  const path = useSyncExternalStore(subscribe, () => window.location.pathname);
  const match = /^\/ships\/([^/]+)\/?$/.exec(path);
  return match?.[1] === undefined ? "" : decodeURIComponent(match[1]);
}

// Opening a ship from the list marks the entry, so its page can go back to the list as it was
// (filters, order and scroll) rather than start a fresh one.
interface FromList {
  fromList: true;
}

function cameFromList(state: unknown): state is FromList {
  return typeof state === "object" && state !== null && "fromList" in state;
}

// Moves to href (a path and query) as a new history entry, as a link would without a reload.
export function navigate(href: string, fromList = false) {
  window.history.pushState(fromList ? { fromList: true } : null, "", href);
  window.dispatchEvent(new PopStateEvent("popstate"));
  window.scrollTo(0, 0);
}

// Back to the list: the very entry the reader came from when there is one, else a fresh list.
export function backToList() {
  if (cameFromList(window.history.state)) {
    window.history.back();
  } else {
    navigate("/");
  }
}

// A plain click on a link this app can show without a reload (not one opening a new tab).
export function isPlainClick(e: {
  button: number;
  metaKey: boolean;
  ctrlKey: boolean;
  shiftKey: boolean;
  altKey: boolean;
}): boolean {
  return e.button === 0 && !e.metaKey && !e.ctrlKey && !e.shiftKey && !e.altKey;
}

// Changes several query-string parameters as one history step ("" removes one). replace edits
// the current entry instead, for changes too small to step back through, such as typing.
export function updateSearch(changes: Record<string, string>, replace = false) {
  const url = new URL(window.location.href);
  for (const [name, value] of Object.entries(changes)) {
    if (value === "") {
      url.searchParams.delete(name);
    } else {
      url.searchParams.set(name, value);
    }
  }
  if (replace) {
    window.history.replaceState(null, "", url);
  } else {
    window.history.pushState(null, "", url);
  }
  window.dispatchEvent(new PopStateEvent("popstate"));
}

// One query-string parameter as state, so a refresh or a shared link keeps it and Back/Forward
// step through changes. "" means absent; change it with updateSearch.
export function useSearchParam(name: string): string {
  return useSyncExternalStore(
    subscribe,
    () => new URLSearchParams(window.location.search).get(name) ?? "",
  );
}
