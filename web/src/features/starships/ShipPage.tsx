import { useEffect } from "react";
import { useListStarshipsQuery } from "../../api/generated";
import { backToList, isPlainClick, navigate } from "../../app/url";
import { ReplicaFlagLink } from "../flags/ReplicaFlagLink";
import { replicaFor } from "../replicas/replicas";
import { formatCount, formatMeasure, formatRange, scaleLabel } from "./format";
import { ScaleStrip } from "./ScaleStrip";
import { ShipStage } from "./ShipStage";

function BackLink() {
  return (
    <a
      href="/"
      className="d-inline-block mb-3"
      onClick={(e) => {
        if (isPlainClick(e)) {
          e.preventDefault();
          backToList();
        }
      }}
    >
      ← Back to Starships
    </a>
  );
}

// One Starship's page: its picture (or replica), size against the fleet, specs, and ways to
// list the ships that share its Manufacturer or Faction.
export function ShipPage({ id }: { id: string }) {
  // The whole fleet, cached with the list, for the to-scale comparison.
  const fleet = useListStarshipsQuery({});
  const starship = fleet.data?.items.find((s) => s.id === id);
  useEffect(() => {
    if (starship === undefined) {
      return;
    }
    document.title = `${starship.name} · Starship Catalog`;
    return () => {
      document.title = "Starship Catalog";
    };
  }, [starship]);

  if (fleet.isLoading) {
    return (
      <div className="d-flex justify-content-center py-5" role="status">
        <div className="spinner-border" aria-hidden="true" />
        <span className="visually-hidden">Loading the Starship…</span>
      </div>
    );
  }
  if (starship === undefined) {
    return (
      <>
        <BackLink />
        <div className="alert alert-secondary" role="alert">
          {fleet.isError ? "The Starship catalog could not be loaded." : "No such Starship."}
        </div>
      </>
    );
  }

  const facts: readonly (readonly [string, string])[] = [
    ["Model", starship.model],
    ["Class", starship.starshipClass],
    ["Crew", formatRange(starship.crew)],
    ["Passengers", formatRange(starship.passengers)],
    ["Cost (credits)", formatCount(starship.costInCredits)],
    ["Length (m)", formatMeasure(starship.lengthMeters)],
    ["Hyperdrive class", formatMeasure(starship.hyperdriveRating)],
  ];
  const listBy = (param: "manufacturer" | "faction", value: string) => {
    navigate(`/?${param}=${encodeURIComponent(value)}`);
  };

  return (
    <article aria-labelledby="ship-title">
      <BackLink />
      <header className="mb-3">
        <h1 id="ship-title" className="h2 mb-0">
          {starship.name}
        </h1>
        <div className="text-body-secondary">{scaleLabel(starship.lengthMeters)}</div>
      </header>
      <div className="row g-4">
        <div className="col-lg-7">
          <div className="ship-page-stage rounded overflow-hidden shadow-sm bg-body pb-2">
            <ShipStage key={starship.id} starship={starship} />
          </div>
        </div>
        <div className="col-lg-5">
          <ScaleStrip starship={starship} fleet={fleet.data?.items ?? []} />
          <div className="mb-3 d-flex flex-wrap gap-2">
            {starship.manufacturers.map((m) => (
              <button
                key={m.id}
                type="button"
                className="btn btn-sm btn-outline-primary rounded-pill"
                onClick={() => {
                  listBy("manufacturer", m.id);
                }}
              >
                All by {m.name}
              </button>
            ))}
          </div>
          {starship.factions.length > 0 && (
            <div className="mb-3">
              <div className="small text-body-secondary mb-1">Flown by</div>
              <div className="d-flex flex-wrap gap-2">
                {starship.factions.map((f) => (
                  <button
                    key={f.id}
                    type="button"
                    className="btn btn-sm btn-outline-secondary rounded-pill"
                    onClick={() => {
                      listBy("faction", f.id);
                    }}
                  >
                    {f.name}
                  </button>
                ))}
              </div>
            </div>
          )}
          <dl className="row mb-0">
            {facts.map(([label, value]) => (
              <div key={label} className="col-6 mb-2">
                <dt className="small text-body-secondary fw-normal">{label}</dt>
                <dd className="mb-0 fw-semibold">{value}</dd>
              </div>
            ))}
          </dl>
          <p className="small text-body-secondary mt-2 mb-0">
            Credited as “{starship.manufacturerCredit}”
          </p>
          {replicaFor(starship) !== null && (
            <div className="mt-3 small">
              <ReplicaFlagLink starship={starship} />
            </div>
          )}
        </div>
      </div>
    </article>
  );
}
