import type { Starship } from "../../api/generated";

interface Props {
  starship: Starship;
  fleet: readonly Starship[];
}

function anchor(x: number): "start" | "middle" | "end" {
  if (x < 50) {
    return "start";
  }
  return x > WIDTH - 50 ? "end" : "middle";
}

const REFERENCES = ["X-wing", "Millennium Falcon", "Star Destroyer", "Death Star"];
const WIDTH = 320;
const PAD = 12;
const LABEL_GAP = 90;

// Where this ship's length sits among the whole fleet, on a log scale (lengths span 5 m to 120 km).
export function ScaleStrip({ starship, fleet }: Props) {
  const measured = fleet.filter(
    (s): s is Starship & { lengthMeters: number } => s.lengthMeters !== null && s.lengthMeters > 0,
  );
  const own = starship.lengthMeters;
  if (own === null || own <= 0 || measured.length < 2) {
    return null;
  }
  const logs = measured.map((s) => Math.log10(s.lengthMeters));
  const low = Math.min(...logs);
  const high = Math.max(...logs);
  const x = (meters: number) =>
    PAD + ((Math.log10(meters) - low) / (high - low || 1)) * (WIDTH - 2 * PAD);
  const shorter = measured.filter((s) => s.lengthMeters < own).length;
  // Reference labels go on the first row unless they would collide with the previous one there.
  const references = measured
    .filter((s) => REFERENCES.includes(s.name) && s.id !== starship.id)
    .map((s) => ({ ship: s, at: x(s.lengthMeters) }))
    .sort((a, b) => a.at - b.at);
  const rowEnds = [-Infinity, -Infinity];
  const labels = references.map(({ ship, at }) => {
    const row = at - (rowEnds[0] ?? -Infinity) >= LABEL_GAP ? 0 : 1;
    rowEnds[row] = at;
    return { ship, at, y: 40 + row * 12 };
  });

  return (
    <figure className="mb-3">
      <figcaption className="small text-body-secondary mb-1">
        To scale: longer than {shorter} of {measured.length} Starships
      </figcaption>
      <svg
        viewBox={`0 0 ${String(WIDTH)} 56`}
        className="w-100"
        role="img"
        aria-label={`${starship.name} is longer than ${String(shorter)} of ${String(measured.length)} Starships`}
      >
        <line x1={PAD} x2={WIDTH - PAD} y1={22} y2={22} className="scale-axis" />
        {measured.map((s) => (
          <circle key={s.id} cx={x(s.lengthMeters)} cy={22} r={2.5} className="scale-dot" />
        ))}
        {labels.map(({ ship, at, y }) => (
          <text key={ship.id} x={at} y={y} textAnchor={anchor(at)} className="scale-label">
            {ship.name}
          </text>
        ))}
        <circle cx={x(own)} cy={22} r={6} className="scale-own" />
        <text x={x(own)} y={10} textAnchor={anchor(x(own))} className="scale-own-label">
          {starship.name}
        </text>
      </svg>
    </figure>
  );
}
