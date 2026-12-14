import { AnimatePresence } from "motion/react";
import { useCallback } from "react";
import { useListManufacturersQuery, useListStarshipsQuery } from "../../api/generated";
import { AnimatedCount } from "./AnimatedCount";
import { ManufacturerSelect } from "./ManufacturerSelect";
import { StarshipDetail } from "./StarshipDetail";
import { StarshipTable } from "./StarshipTable";
import { useSearchParam } from "./useSearchParam";

export function StarshipsPage() {
  const [manufacturer, setManufacturer] = useSearchParam("manufacturer");
  const [shipId, setShipId] = useSearchParam("ship");
  const manufacturers = useListManufacturersQuery();
  const starships = useListStarshipsQuery(manufacturer === "" ? {} : { manufacturer });
  const open = starships.data?.items.find((s) => s.id === shipId);
  const closeSheet = useCallback(() => {
    setShipId("");
  }, [setShipId]);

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
      {starships.isLoading ? (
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
            <span className="d-md-none"> · tap one to inspect it</span>
          </p>
          <div className={starships.isFetching ? "fetching" : undefined}>
            <StarshipTable
              starships={starships.data.items}
              onOpen={(s) => {
                setShipId(s.id);
              }}
            />
          </div>
        </>
      )}
      <AnimatePresence>
        {open !== undefined && (
          <StarshipDetail
            key={open.id}
            starship={open}
            onClose={closeSheet}
            onPickManufacturer={(id) => {
              const url = new URL(window.location.href);
              url.searchParams.set("manufacturer", id);
              url.searchParams.delete("ship");
              window.history.pushState(null, "", url);
              window.dispatchEvent(new PopStateEvent("popstate"));
            }}
          />
        )}
      </AnimatePresence>
    </>
  );
}
