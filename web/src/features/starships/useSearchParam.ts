import { useCallback, useSyncExternalStore } from "react";

function subscribe(onChange: () => void) {
  window.addEventListener("popstate", onChange);
  return () => {
    window.removeEventListener("popstate", onChange);
  };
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
      const url = new URL(window.location.href);
      if (next === "") {
        url.searchParams.delete(name);
      } else {
        url.searchParams.set(name, next);
      }
      window.history.pushState(null, "", url);
      window.dispatchEvent(new PopStateEvent("popstate"));
    },
    [name],
  );
  return [value, set];
}
