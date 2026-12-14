import { useEffect, useId, useState } from "react";
import type { Facets } from "../../api/generated";
import { FilterSelect } from "./FilterSelect";
import {
  FACETS,
  type FacetParam,
  NO_FILTERS,
  SORTS,
  type Sorting,
  isSortKey,
} from "./catalogParams";
import { updateSearch } from "./useSearchParam";

const SEARCH_DELAY_MS = 250;

interface Props {
  query: string;
  choices: Record<FacetParam, string>;
  facets: Facets | undefined;
  sorting: Sorting;
}

export function CatalogFilters({ query, choices, facets, sorting }: Props) {
  const searchId = useId();
  const sortId = useId();
  const panelId = useId();
  const [text, setText] = useState(query);
  const [shownQuery, setShownQuery] = useState(query);
  const [open, setOpen] = useState(false);
  // Follow the URL when it changes elsewhere (Clear filters, Back).
  if (query !== shownQuery) {
    setShownQuery(query);
    setText(query);
  }
  // Typing edits the current history entry once the reader pauses.
  useEffect(() => {
    if (text === query) {
      return;
    }
    const timer = window.setTimeout(() => {
      updateSearch({ q: text }, true);
    }, SEARCH_DELAY_MS);
    return () => {
      window.clearTimeout(timer);
    };
  }, [text, query]);
  const chosen = FACETS.filter((f) => choices[f.param] !== "").length;
  const filtering = chosen > 0 || query !== "";

  return (
    <div className="catalog-filters mb-3">
      <div className="catalog-filters-top">
        <div>
          <label htmlFor={searchId} className="form-label fw-semibold">
            Search
          </label>
          <input
            id={searchId}
            type="search"
            className="form-control"
            placeholder="Name or model"
            maxLength={60}
            value={text}
            onChange={(e) => {
              setText(e.target.value);
            }}
          />
        </div>
        <div>
          <label htmlFor={sortId} className="form-label fw-semibold">
            Sort
          </label>
          <select
            id={sortId}
            className="form-select"
            value={`${sorting.by}:${sorting.descending ? "desc" : "asc"}`}
            onChange={(e) => {
              const [by = "", order = ""] = e.target.value.split(":");
              if (isSortKey(by)) {
                updateSearch({
                  sort: by === "length" ? "" : by,
                  order: order === "desc" ? "desc" : "",
                });
              }
            }}
          >
            {Object.entries(SORTS).flatMap(([by, [asc, desc]]) => [
              <option key={`${by}:asc`} value={`${by}:asc`}>
                {asc}
              </option>,
              <option key={`${by}:desc`} value={`${by}:desc`}>
                {desc}
              </option>,
            ])}
          </select>
        </div>
        <button
          type="button"
          className="btn btn-outline-secondary d-md-none filters-toggle"
          aria-expanded={open}
          aria-controls={panelId}
          onClick={() => {
            setOpen(!open);
          }}
        >
          Filters{chosen > 0 && <span className="badge text-bg-primary ms-2">{chosen}</span>}
        </button>
      </div>
      <div id={panelId} className={open ? "catalog-facets" : "catalog-facets collapsed-on-phones"}>
        {FACETS.map((f) => (
          <FilterSelect
            key={f.param}
            label={f.label}
            allLabel={f.allLabel}
            options={facets?.[f.param] ?? []}
            value={choices[f.param]}
            onChange={(id) => {
              updateSearch({ [f.param]: id });
            }}
          />
        ))}
      </div>
      {filtering && (
        <button
          type="button"
          className="btn btn-link clear-filters"
          onClick={() => {
            updateSearch(NO_FILTERS);
          }}
        >
          Clear filters
        </button>
      )}
    </div>
  );
}
