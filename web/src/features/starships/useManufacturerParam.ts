import { useCallback, useSyncExternalStore } from "react";

const PARAM = "manufacturer";

function subscribe(onChange: () => void) {
  window.addEventListener("popstate", onChange);
  return () => {
    window.removeEventListener("popstate", onChange);
  };
}

function read(): string {
  return new URLSearchParams(window.location.search).get(PARAM) ?? "";
}

// The selected Manufacturer id lives in the URL (?manufacturer=...), so a refresh or a shared link
// keeps the filter and Back/Forward step through selections. "" means every Manufacturer.
export function useManufacturerParam(): [string, (id: string) => void] {
  const selected = useSyncExternalStore(subscribe, read);
  const select = useCallback((id: string) => {
    const url = new URL(window.location.href);
    if (id === "") {
      url.searchParams.delete(PARAM);
    } else {
      url.searchParams.set(PARAM, id);
    }
    window.history.pushState(null, "", url);
    window.dispatchEvent(new PopStateEvent("popstate"));
  }, []);
  return [selected, select];
}
