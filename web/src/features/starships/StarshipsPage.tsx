import { useListManufacturersQuery, useListStarshipsQuery } from "../../api/generated";
import { ManufacturerSelect } from "./ManufacturerSelect";
import { StarshipTable } from "./StarshipTable";
import { useManufacturerParam } from "./useManufacturerParam";

export function StarshipsPage() {
  const [manufacturer, setManufacturer] = useManufacturerParam();
  const manufacturers = useListManufacturersQuery();
  const starships = useListStarshipsQuery(manufacturer === "" ? {} : { manufacturer });

  return (
    <>
      <div className="d-flex flex-wrap align-items-end justify-content-between gap-3 mb-3">
        <h1 className="h3 mb-0">Starships</h1>
        <div style={{ minWidth: "min(100%, 22rem)" }}>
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
          <p className="text-body-secondary mb-2" aria-live="polite">
            Showing {starships.data.items.length} of {starships.data.total} Starships
          </p>
          <div style={{ opacity: starships.isFetching ? 0.6 : 1, transition: "opacity 150ms" }}>
            <StarshipTable starships={starships.data.items} />
          </div>
        </>
      )}
    </>
  );
}
