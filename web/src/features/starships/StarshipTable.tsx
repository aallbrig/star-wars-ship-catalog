import { AnimatePresence, motion, useReducedMotion } from "motion/react";
import type { Starship } from "../../api/generated";
import { isPlainClick, navigate, shipPath } from "../../app/url";
import { ShipThumb } from "./ShipPicture";
import { formatCompact, formatCount, formatLength, formatMeasure, formatRange } from "./format";
import type { SortKey, Sorting } from "./catalogParams";

// Phone rows show the first Factions (in the order each took the ship up) and a count of the rest.
const VISIBLE_FACTIONS = 2;

interface Props {
  starships: readonly Starship[];
  sorting: Sorting;
  onSort: (by: SortKey) => void;
}

const wide = "d-none d-md-table-cell";

interface HeaderProps {
  by: SortKey;
  label: string;
  className: string;
  sorting: Sorting;
  onSort: (by: SortKey) => void;
}

// A column header that sorts by its column; aria-sort tells assistive tech the current order.
function SortHeader({ by, label, className, sorting, onSort }: HeaderProps) {
  const active = sorting.by === by;
  return (
    <th
      scope="col"
      className={className}
      aria-sort={active ? (sorting.descending ? "descending" : "ascending") : undefined}
    >
      <button
        type="button"
        className="sort-header"
        onClick={() => {
          onSort(by);
        }}
      >
        {label}
        <span aria-hidden="true" className={active ? "sort-arrow" : "sort-arrow invisible"}>
          {active && sorting.descending ? "▼" : "▲"}
        </span>
      </button>
    </th>
  );
}

// Each row opens its Starship's page; the name is a real link, so it can open in a new tab too.
export function StarshipTable({ starships, sorting, onSort }: Props) {
  const reduceMotion = useReducedMotion() === true;
  const sortable = { sorting, onSort };
  return (
    <div className="table-responsive shadow-sm rounded bg-body">
      <table className="table table-hover align-middle mb-0 starship-table">
        <thead className="table-dark">
          <tr>
            <SortHeader by="name" label="Name" className="" {...sortable} />
            <th scope="col" className={wide}>
              Model
            </th>
            <th scope="col" className={wide}>
              Class
            </th>
            <th scope="col" className={wide}>
              Manufacturer
            </th>
            <SortHeader by="crew" label="Crew" className={`numeric ${wide}`} {...sortable} />
            <SortHeader
              by="passengers"
              label="Passengers"
              className={`numeric ${wide}`}
              {...sortable}
            />
            <SortHeader
              by="cost"
              label="Cost (credits)"
              className={`numeric ${wide}`}
              {...sortable}
            />
            <SortHeader
              by="length"
              label="Length (m)"
              className={`numeric ${wide}`}
              {...sortable}
            />
            <SortHeader
              by="hyperdrive"
              label="Hyperdrive"
              className={`numeric ${wide}`}
              {...sortable}
            />
          </tr>
        </thead>
        <tbody>
          <AnimatePresence initial={false} mode="popLayout">
            {starships.map((s) => (
              <motion.tr
                key={s.id}
                layout={!reduceMotion}
                initial={reduceMotion ? false : { opacity: 0, y: 8 }}
                animate={{ opacity: 1, y: 0 }}
                exit={reduceMotion ? {} : { opacity: 0 }}
                transition={{ duration: 0.2 }}
                className="starship-row"
                onClick={() => {
                  navigate(shipPath(s.id), true);
                }}
              >
                <th scope="row">
                  <div className="d-flex align-items-center gap-2">
                    <ShipThumb starship={s} />
                    <div>
                      <a
                        href={shipPath(s.id)}
                        className="fw-semibold text-body text-decoration-none"
                        onClick={(e) => {
                          e.stopPropagation();
                          if (isPlainClick(e)) {
                            e.preventDefault();
                            navigate(shipPath(s.id), true);
                          }
                        }}
                      >
                        {s.name}
                      </a>
                      <div className="d-md-none small text-body-secondary fw-normal">
                        {s.starshipClass} · {s.manufacturers.map((m) => m.name).join(", ")}
                      </div>
                      <dl className="d-md-none row-stats small fw-normal mb-0">
                        <div>
                          <dt>Length</dt>
                          <dd>{formatLength(s.lengthMeters)}</dd>
                        </div>
                        <div>
                          <dt>Crew</dt>
                          <dd>{formatRange(s.crew)}</dd>
                        </div>
                        <div>
                          <dt>Passengers</dt>
                          <dd>{formatRange(s.passengers)}</dd>
                        </div>
                        <div>
                          <dt>Cost</dt>
                          <dd>{formatCompact(s.costInCredits)}</dd>
                        </div>
                        <div>
                          <dt>Hyperdrive</dt>
                          <dd>{formatMeasure(s.hyperdriveRating)}</dd>
                        </div>
                      </dl>
                      {s.factions.length > 0 && (
                        <div className="d-md-none row-factions">
                          {s.factions.slice(0, VISIBLE_FACTIONS).map((f) => (
                            <span key={f.id} className="badge rounded-pill text-bg-light border">
                              {f.name}
                            </span>
                          ))}
                          {s.factions.length > VISIBLE_FACTIONS && (
                            <span
                              className="badge rounded-pill text-bg-light border"
                              title={s.factions
                                .slice(VISIBLE_FACTIONS)
                                .map((f) => f.name)
                                .join(", ")}
                            >
                              +{s.factions.length - VISIBLE_FACTIONS}
                            </span>
                          )}
                        </div>
                      )}
                    </div>
                  </div>
                </th>
                <td className={wide}>{s.model}</td>
                <td className={wide}>{s.starshipClass}</td>
                <td className={wide}>{s.manufacturerCredit}</td>
                <td className={`numeric ${wide}`}>{formatRange(s.crew)}</td>
                <td className={`numeric ${wide}`}>{formatRange(s.passengers)}</td>
                <td className={`numeric ${wide}`}>{formatCount(s.costInCredits)}</td>
                <td className={`numeric ${wide}`}>{formatMeasure(s.lengthMeters)}</td>
                <td className={`numeric ${wide}`}>{formatMeasure(s.hyperdriveRating)}</td>
              </motion.tr>
            ))}
          </AnimatePresence>
        </tbody>
      </table>
    </div>
  );
}
