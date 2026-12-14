import { useCallback, useSyncExternalStore } from "react";

function subscribe(onChange: () => void) {
  window.addEventListener("popstate", onChange);
  return () => {
    window.removeEventListener("popstate", onChange);
  };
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
// step through changes. "" means absent.
export function useSearchParam(name: string): [string, (value: string) => void] {
  const value = useSyncExternalStore(
    subscribe,
    () => new URLSearchParams(window.location.search).get(name) ?? "",
  );
  const set = useCallback(
    (next: string) => {
      updateSearch({ [name]: next });
    },
    [name],
  );
  return [value, set];
}
