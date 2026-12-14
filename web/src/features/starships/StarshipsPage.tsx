import { AnimatePresence } from "motion/react";
import { useCallback } from "react";
import { type ListStarshipsApiArg, useListStarshipsQuery } from "../../api/generated";
import { AnimatedCount } from "./AnimatedCount";
import { CatalogFilters } from "./CatalogFilters";
import { StarshipPanel, StarshipSheet } from "./StarshipDetail";
import { StarshipTable } from "./StarshipTable";
import { describeSort, NO_FILTERS, type SortKey, sortFromUrl } from "./catalogParams";
import { useMediaQuery } from "./useMediaQuery";
import { updateSearch, useSearchParam } from "./useSearchParam";

// The request for what the URL holds, leaving out what is unset so an unfiltered request (and
// its cache entry) stays bare. The URL is untyped input: an option the API does not know comes
// back as a 400, shown with a way to clear the filters.
function listArg(params: Record<string, string>): ListStarshipsApiArg {
  return Object.fromEntries(Object.entries(params).filter(([, v]) => v !== ""));
}

export function StarshipsPage() {
  const [q] = useSearchParam("q");
  const [type] = useSearchParam("type");
  const [size] = useSearchParam("size");
  const [faction] = useSearchParam("faction");
  const [manufacturer] = useSearchParam("manufacturer");
  const [sort] = useSearchParam("sort");
  const [order] = useSearchParam("order");
  const [shipId, setShipId] = useSearchParam("ship");
  const sorting = sortFromUrl(sort, order);
  const choices = { type, size, faction, manufacturer };
  const starships = useListStarshipsQuery(
    listArg({
      q: q.trim(),
      ...choices,
      sort: sorting.by === "length" ? "" : sorting.by,
      order: sorting.descending ? "desc" : "",
    }),
  );
  // The whole fleet (cached) for the to-scale comparison and for a ship outside the filter.
  const fleet = useListStarshipsQuery({});
  const open = fleet.data?.items.find((s) => s.id === shipId);
  const docked = useMediaQuery("(min-width: 1200px)");
  const closeSheet = useCallback(() => {
    setShipId("");
  }, [setShipId]);
  // A column header sorts by it, and a second press reverses the order.
  const sortBy = (by: SortKey) => {
    const descending = by === sorting.by && !sorting.descending;
    updateSearch({ sort: by === "length" ? "" : by, order: descending ? "desc" : "" });
  };
  const detail =
    open === undefined
      ? undefined
      : {
          starship: open,
          fleet: fleet.data?.items ?? [],
          onClose: closeSheet,
          // A pick from a ship narrows to it alone, replacing any other filter.
          onPickFilter: (param: "manufacturer" | "faction", id: string) => {
            updateSearch({ ...NO_FILTERS, [param]: id });
            if (!docked) {
              closeSheet();
            }
          },
        };

  const list = starships.isLoading ? (
    <div className="d-flex justify-content-center py-5" role="status">
      <div className="spinner-border" aria-hidden="true" />
      <span className="visually-hidden">Loading Starships…</span>
    </div>
  ) : starships.isError || starships.data === undefined ? (
    <div
      className="alert alert-danger d-flex justify-content-between align-items-center"
      role="alert"
    >
      <span>The Starship catalog could not be loaded.</span>
      <button
        type="button"
        className="btn btn-sm btn-outline-danger"
        onClick={() => {
          updateSearch(NO_FILTERS);
        }}
      >
        Clear filters
      </button>
    </div>
  ) : (
    <>
      <p
        className="text-body-secondary mb-2"
        role="status"
        aria-label={`Showing ${String(starships.data.items.length)} of ${String(starships.data.total)} Starships`}
      >
        Showing <AnimatedCount value={starships.data.items.length} /> of {starships.data.total}{" "}
        Starships, {describeSort(sorting).toLowerCase()}
        <span className="d-xl-none"> · tap one to inspect it</span>
      </p>
      {starships.data.items.length === 0 && (
        <div className="alert alert-secondary d-flex justify-content-between align-items-center">
          <span>No Starships match these filters.</span>
          <button
            type="button"
            className="btn btn-sm btn-outline-secondary"
            onClick={() => {
              updateSearch(NO_FILTERS);
            }}
          >
            Clear filters
          </button>
        </div>
      )}
      <div className={starships.isFetching ? "fetching" : undefined}>
        <StarshipTable
          starships={starships.data.items}
          selectedId={shipId}
          sorting={sorting}
          onSort={sortBy}
          onOpen={(s) => {
            setShipId(s.id);
          }}
        />
      </div>
    </>
  );

  return (
    <>
      <h1 className="h3 mb-3">Starships</h1>
      <CatalogFilters
        query={q}
        choices={choices}
        facets={starships.data?.facets}
        sorting={sorting}
      />
      {docked ? (
        <div className="row g-4">
          <div className="col-7">{list}</div>
          <div className="col-5">
            <div className="docked-column">
              {detail === undefined ? (
                <div className="docked-empty rounded text-center p-5">
                  <p className="h5 mb-2">Pick a Starship</p>
                  <p className="text-body-secondary mb-0">
                    Its picture, size against the fleet and specs appear here.
                  </p>
                </div>
              ) : (
                <StarshipPanel {...detail} />
              )}
            </div>
          </div>
        </div>
      ) : (
        list
      )}
      <AnimatePresence>
        {!docked && detail !== undefined && <StarshipSheet key={detail.starship.id} {...detail} />}
      </AnimatePresence>
    </>
  );
}
