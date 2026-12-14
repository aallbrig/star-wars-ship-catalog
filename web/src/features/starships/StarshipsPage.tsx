import { AnimatePresence } from "motion/react";
import { useCallback } from "react";
import { useListManufacturersQuery, useListStarshipsQuery } from "../../api/generated";
import { AnimatedCount } from "./AnimatedCount";
import { ManufacturerSelect } from "./ManufacturerSelect";
import { StarshipPanel, StarshipSheet } from "./StarshipDetail";
import { StarshipTable } from "./StarshipTable";
import { useMediaQuery } from "./useMediaQuery";
import { useSearchParam } from "./useSearchParam";

export function StarshipsPage() {
  const [manufacturer, setManufacturer] = useSearchParam("manufacturer");
  const [shipId, setShipId] = useSearchParam("ship");
  const manufacturers = useListManufacturersQuery();
  const starships = useListStarshipsQuery(manufacturer === "" ? {} : { manufacturer });
  // The whole fleet (cached) for the to-scale comparison and for a ship outside the filter.
  const fleet = useListStarshipsQuery({});
  const open = fleet.data?.items.find((s) => s.id === shipId);
  const docked = useMediaQuery("(min-width: 1200px)");
  const closeSheet = useCallback(() => {
    setShipId("");
  }, [setShipId]);
  const pickManufacturer = useCallback((id: string) => {
    const url = new URL(window.location.href);
    url.searchParams.set("manufacturer", id);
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
          onPickManufacturer: (id: string) => {
            pickManufacturer(id);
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
        Starships
        <span className="d-xl-none"> · tap one to inspect it</span>
      </p>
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
        <div className="filter">
          <ManufacturerSelect
            manufacturers={manufacturers.data?.items ?? []}
            value={manufacturer}
            onChange={setManufacturer}
            disabled={manufacturers.isLoading}
          />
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
