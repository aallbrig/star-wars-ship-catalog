import { AnimatePresence } from "motion/react";
import { useCallback } from "react";
import {
  useListFactionsQuery,
  useListManufacturersQuery,
  useListStarshipsQuery,
} from "../../api/generated";
import { AnimatedCount } from "./AnimatedCount";
import { FilterSelect } from "./FilterSelect";
import { StarshipPanel, StarshipSheet } from "./StarshipDetail";
import { StarshipTable } from "./StarshipTable";
import { useMediaQuery } from "./useMediaQuery";
import { useSearchParam } from "./useSearchParam";

export function StarshipsPage() {
  const [manufacturer, setManufacturer] = useSearchParam("manufacturer");
  const [faction, setFaction] = useSearchParam("faction");
  const [shipId, setShipId] = useSearchParam("ship");
  const manufacturers = useListManufacturersQuery();
  const factions = useListFactionsQuery();
  const starships = useListStarshipsQuery({
    ...(manufacturer === "" ? {} : { manufacturer }),
    ...(faction === "" ? {} : { faction }),
  });
  // The whole fleet (cached) for the to-scale comparison and for a ship outside the filter.
  const fleet = useListStarshipsQuery({});
  const open = fleet.data?.items.find((s) => s.id === shipId);
  const docked = useMediaQuery("(min-width: 1200px)");
  const closeSheet = useCallback(() => {
    setShipId("");
  }, [setShipId]);
  // Narrow to one Manufacturer or Faction, alone: a pick from a ship replaces any other filter.
  const pickFilter = useCallback((param: "manufacturer" | "faction", id: string) => {
    const url = new URL(window.location.href);
    url.searchParams.delete("manufacturer");
    url.searchParams.delete("faction");
    url.searchParams.set(param, id);
    window.history.pushState(null, "", url);
    window.dispatchEvent(new PopStateEvent("popstate"));
  }, []);
  const clearFilters = useCallback(() => {
    const url = new URL(window.location.href);
    url.searchParams.delete("manufacturer");
    url.searchParams.delete("faction");
    window.history.pushState(null, "", url);
    window.dispatchEvent(new PopStateEvent("popstate"));
  }, []);
  const detail =
    open === undefined
      ? undefined
      : {
          starship: open,
          fleet: fleet.data?.items ?? [],
          onClose: closeSheet,
          onPickFilter: (param: "manufacturer" | "faction", id: string) => {
            pickFilter(param, id);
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
    <div className="alert alert-danger" role="alert">
      The Starship catalog could not be loaded.
    </div>
  ) : (
    <>
      <p
        className="text-body-secondary mb-2"
        role="status"
        aria-label={`Showing ${String(starships.data.items.length)} of ${String(starships.data.total)} Starships`}
      >
        Showing <AnimatedCount value={starships.data.items.length} /> of {starships.data.total}{" "}
        Starships, smallest first
        <span className="d-xl-none"> · tap one to inspect it</span>
      </p>
      {starships.data.items.length === 0 && (
        <div className="alert alert-secondary d-flex justify-content-between align-items-center">
          <span>No Starships match these filters.</span>
          <button type="button" className="btn btn-sm btn-outline-secondary" onClick={clearFilters}>
            Clear filters
          </button>
        </div>
      )}
      <div className={starships.isFetching ? "fetching" : undefined}>
        <StarshipTable
          starships={starships.data.items}
          selectedId={shipId}
          onOpen={(s) => {
            setShipId(s.id);
          }}
        />
      </div>
    </>
  );

  return (
    <>
      <div className="d-flex flex-wrap align-items-end justify-content-between gap-3 mb-3">
        <h1 className="h3 mb-0">Starships</h1>
        <div className="filters">
          <FilterSelect
            label="Manufacturer"
            allLabel="All manufacturers"
            options={manufacturers.data?.items ?? []}
            value={manufacturer}
            onChange={setManufacturer}
            disabled={manufacturers.isLoading}
          />
          <FilterSelect
            label="Faction"
            allLabel="All factions"
            options={factions.data?.items ?? []}
            value={faction}
            onChange={setFaction}
            disabled={factions.isLoading}
          />
          {(manufacturer !== "" || faction !== "") && (
            <button type="button" className="btn btn-link clear-filters" onClick={clearFilters}>
              Clear filters
            </button>
          )}
        </div>
      </div>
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
