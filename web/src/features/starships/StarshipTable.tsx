import type { Starship } from "../../api/generated";
import { formatCount, formatMeasure, formatRange } from "./format";

interface Props {
  starships: readonly Starship[];
}

export function StarshipTable({ starships }: Props) {
  return (
    <div className="table-responsive shadow-sm rounded bg-body">
      <table className="table table-striped table-hover align-middle mb-0 starship-table">
        <thead className="table-dark">
          <tr>
            <th scope="col">Name</th>
            <th scope="col">Model</th>
            <th scope="col">Class</th>
            <th scope="col">Manufacturer</th>
            <th scope="col" className="numeric">
              Crew
            </th>
            <th scope="col" className="numeric">
              Passengers
            </th>
            <th scope="col" className="numeric">
              Cost (credits)
            </th>
            <th scope="col" className="numeric">
              Length (m)
            </th>
            <th scope="col" className="numeric">
              Hyperdrive
            </th>
          </tr>
        </thead>
        <tbody>
          {starships.map((s) => (
            <tr key={s.id}>
              <th scope="row">{s.name}</th>
              <td>{s.model}</td>
              <td>{s.starshipClass}</td>
              <td>{s.manufacturerCredit}</td>
              <td className="numeric">{formatRange(s.crew)}</td>
              <td className="numeric">{formatRange(s.passengers)}</td>
              <td className="numeric">{formatCount(s.costInCredits)}</td>
              <td className="numeric">{formatMeasure(s.lengthMeters)}</td>
              <td className="numeric">{formatMeasure(s.hyperdriveRating)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
