import { AnimatePresence, motion, useReducedMotion } from "motion/react";
import type { Starship } from "../../api/generated";
import { ShipThumb } from "./ShipPicture";
import { formatCount, formatMeasure, formatRange } from "./format";

interface Props {
  starships: readonly Starship[];
  selectedId: string;
  onOpen: (starship: Starship) => void;
}

const wide = "d-none d-md-table-cell";

export function StarshipTable({ starships, selectedId, onOpen }: Props) {
  const reduceMotion = useReducedMotion() === true;
  return (
    <div className="table-responsive shadow-sm rounded bg-body">
      <table className="table table-hover align-middle mb-0 starship-table">
        <thead className="table-dark">
          <tr>
            <th scope="col">Name</th>
            <th scope="col" className={wide}>
              Model
            </th>
            <th scope="col" className={wide}>
              Class
            </th>
            <th scope="col" className={wide}>
              Manufacturer
            </th>
            <th scope="col" className={`numeric ${wide}`}>
              Crew
            </th>
            <th scope="col" className={`numeric ${wide}`}>
              Passengers
            </th>
            <th scope="col" className={`numeric ${wide}`}>
              Cost (credits)
            </th>
            <th scope="col" className="numeric">
              Length (m)
            </th>
            <th scope="col" className={`numeric ${wide}`}>
              Hyperdrive
            </th>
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
                className={s.id === selectedId ? "starship-row table-active" : "starship-row"}
                onClick={() => {
                  onOpen(s);
                }}
              >
                <th scope="row">
                  <div className="d-flex align-items-center gap-2">
                    <ShipThumb starship={s} />
                    <div>
                      <button
                        type="button"
                        className="btn btn-link p-0 text-start fw-semibold text-body text-decoration-none"
                        onClick={(e) => {
                          e.stopPropagation();
                          onOpen(s);
                        }}
                      >
                        {s.name}
                      </button>
                      <div className="d-md-none small text-body-secondary fw-normal">
                        {s.starshipClass} · {s.manufacturers.map((m) => m.name).join(", ")}
                      </div>
                    </div>
                  </div>
                </th>
                <td className={wide}>{s.model}</td>
                <td className={wide}>{s.starshipClass}</td>
                <td className={wide}>{s.manufacturerCredit}</td>
                <td className={`numeric ${wide}`}>{formatRange(s.crew)}</td>
                <td className={`numeric ${wide}`}>{formatRange(s.passengers)}</td>
                <td className={`numeric ${wide}`}>{formatCount(s.costInCredits)}</td>
                <td className="numeric">{formatMeasure(s.lengthMeters)}</td>
                <td className={`numeric ${wide}`}>{formatMeasure(s.hyperdriveRating)}</td>
              </motion.tr>
            ))}
          </AnimatePresence>
        </tbody>
      </table>
    </div>
  );
}
