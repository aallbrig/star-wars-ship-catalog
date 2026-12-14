import { type ListStarshipsApiArg, useListStarshipsQuery } from "../../api/generated";
import { AnimatedCount } from "./AnimatedCount";
import { CatalogFilters } from "./CatalogFilters";
import { StarshipTable } from "./StarshipTable";
import { describeSort, NO_FILTERS, type SortKey, sortFromUrl } from "./catalogParams";
import { updateSearch, useSearchParam } from "../../app/url";

// The request for what the URL holds, leaving out what is unset so an unfiltered request (and
// its cache entry) stays bare. The URL is untyped input: an option the API does not know comes
// back as a 400, shown with a way to clear the filters.
function listArg(params: Record<string, string>): ListStarshipsApiArg {
  return Object.fromEntries(Object.entries(params).filter(([, v]) => v !== ""));
}

export function StarshipsPage() {
  const q = useSearchParam("q");
  const type = useSearchParam("type");
  const size = useSearchParam("size");
  const faction = useSearchParam("faction");
  const manufacturer = useSearchParam("manufacturer");
  const sort = useSearchParam("sort");
  const order = useSearchParam("order");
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
  // A column header sorts by it, and a second press reverses the order.
  const sortBy = (by: SortKey) => {
    const descending = by === sorting.by && !sorting.descending;
    updateSearch({ sort: by === "length" ? "" : by, order: descending ? "desc" : "" });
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
        <StarshipTable starships={starships.data.items} sorting={sorting} onSort={sortBy} />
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
      {list}
    </>
  );
}
