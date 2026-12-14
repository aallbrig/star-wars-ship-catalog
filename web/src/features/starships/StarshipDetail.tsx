import { motion, useReducedMotion } from "motion/react";
import { useEffect, useRef } from "react";
import type { Starship } from "../../api/generated";
import { formatCount, formatMeasure, formatRange, scaleLabel } from "./format";
import { ScaleStrip } from "./ScaleStrip";
import { ShipStage } from "./ShipStage";
import { ReplicaFlagLink } from "../flags/ReplicaFlagLink";
import { replicaFor } from "../replicas/replicas";

interface Props {
  starship: Starship;
  fleet: readonly Starship[];
  onClose: () => void;
  onPickFilter: (param: "manufacturer" | "faction", id: string) => void;
}

function DetailBody({ starship, fleet, onClose, onPickFilter }: Props) {
  const close = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    close.current?.focus({ preventScroll: true });
  }, [starship.id]);

  const facts: readonly (readonly [string, string])[] = [
    ["Model", starship.model],
    ["Class", starship.starshipClass],
    ["Crew", formatRange(starship.crew)],
    ["Passengers", formatRange(starship.passengers)],
    ["Cost (credits)", formatCount(starship.costInCredits)],
    ["Length (m)", formatMeasure(starship.lengthMeters)],
    ["Hyperdrive class", formatMeasure(starship.hyperdriveRating)],
  ];

  return (
    <>
      <div className="d-flex align-items-start justify-content-between gap-2 p-3 pb-2">
        <div>
          <h2 id="detail-title" className="h4 mb-0">
            {starship.name}
          </h2>
          <div className="text-body-secondary small">{scaleLabel(starship.lengthMeters)}</div>
        </div>
        <button
          ref={close}
          type="button"
          className="btn-close"
          aria-label="Close"
          onClick={onClose}
        />
      </div>
      <div className="sheet-body">
        <ShipStage key={starship.id} starship={starship} />
        <div className="p-3">
          <ScaleStrip starship={starship} fleet={fleet} />
          <div className="mb-3 d-flex flex-wrap gap-2">
            {starship.manufacturers.map((m) => (
              <button
                key={m.id}
                type="button"
                className="btn btn-sm btn-outline-primary rounded-pill"
                onClick={() => {
                  onPickFilter("manufacturer", m.id);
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
                      onPickFilter("faction", f.id);
                    }}
                  >
                    {f.name}
                  </button>
                ))}
              </div>
            </div>
          )}
          <dl className="row mb-0 small">
            {facts.map(([label, value]) => (
              <div key={label} className="col-6 mb-2">
                <dt className="text-body-secondary fw-normal">{label}</dt>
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
    </>
  );
}

// Phones and tablets: a modal sheet sliding up from the bottom (CSS sets the geometry).
export function StarshipSheet(props: Props) {
  const { onClose } = props;
  const reduceMotion = useReducedMotion() === true;
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        onClose();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("keydown", onKey);
    };
  }, [onClose]);

  return (
    <>
      <motion.div
        className="sheet-backdrop"
        initial={{ opacity: 0 }}
        animate={{ opacity: 1 }}
        exit={{ opacity: 0 }}
        onClick={onClose}
      />
      <motion.aside
        className="sheet bg-body shadow-lg"
        role="dialog"
        aria-modal="true"
        aria-labelledby="detail-title"
        initial={reduceMotion ? { opacity: 0 } : { opacity: 0, y: 40 }}
        animate={{ opacity: 1, y: 0 }}
        exit={reduceMotion ? { opacity: 0 } : { opacity: 0, y: 40 }}
        transition={{ type: "spring", stiffness: 320, damping: 32 }}
      >
        <DetailBody {...props} />
      </motion.aside>
    </>
  );
}

// Wide screens: docked beside the table, no overlay.
export function StarshipPanel(props: Props) {
  const reduceMotion = useReducedMotion() === true;
  return (
    <motion.section
      key={props.starship.id}
      className="docked-panel bg-body shadow-sm rounded"
      aria-labelledby="detail-title"
      initial={reduceMotion ? false : { opacity: 0, x: 16 }}
      animate={{ opacity: 1, x: 0 }}
      transition={{ duration: 0.25 }}
    >
      <DetailBody {...props} />
    </motion.section>
  );
}
