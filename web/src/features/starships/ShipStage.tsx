import { lazy, Suspense, useState } from "react";
import type { Starship } from "../../api/generated";
import { useFlag } from "../flags/flags";
import { replicaFor } from "../replicas/replicas";
import { ShipHero } from "./ShipPicture";

const ReplicaViewer = lazy(() => import("../replicas/ReplicaViewer"));

type View = "3d" | "picture";

// The ship's picture, or, with the 3D replicas flag on and a replica known, an interactive
// replica with a switch back to the picture.
export function ShipStage({ starship }: { starship: Starship }) {
  const flagOn = useFlag("ship-replicas");
  const replica = flagOn ? replicaFor(starship) : null;
  const [view, setView] = useState<View>("3d");

  if (replica === null) {
    return <ShipHero starship={starship} />;
  }
  return (
    <div className="ship-stage">
      <div className="stage-switch btn-group btn-group-sm" role="group" aria-label="View">
        {(["3d", "picture"] as const).map((v) => (
          <button
            key={v}
            type="button"
            className={`btn ${view === v ? "btn-light" : "btn-outline-light"}`}
            aria-pressed={view === v}
            onClick={() => {
              setView(v);
            }}
          >
            {v === "3d" ? "3D" : "Picture"}
          </button>
        ))}
      </div>
      {view === "picture" ? (
        <ShipHero starship={starship} />
      ) : (
        <figure className="mb-0">
          <Suspense
            fallback={
              <div className="replica-viewer">
                <div className="replica-status">
                  <div className="spinner-border text-light" role="status">
                    <span className="visually-hidden">Loading 3D replica…</span>
                  </div>
                </div>
              </div>
            }
          >
            <ReplicaViewer replica={replica} name={starship.name} />
          </Suspense>
          <figcaption className="ship-credit small">
            3D:{" "}
            {replica.credit.href === null ? (
              replica.credit.text
            ) : (
              <a href={replica.credit.href} target="_blank" rel="noreferrer">
                {replica.credit.text}
              </a>
            )}
          </figcaption>
        </figure>
      )}
    </div>
  );
}
