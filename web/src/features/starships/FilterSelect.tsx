import { useId } from "react";
import type { Option } from "../../api/generated";

interface Props {
  label: string;
  allLabel: string;
  options: readonly Option[];
  value: string;
  onChange: (id: string) => void;
}

// One facet as a select. Each option shows how many Starships it would leave given the other
// filters; one that would leave none is disabled unless it is the current choice.
export function FilterSelect({ label, allLabel, options, value, onChange }: Props) {
  const id = useId();
  return (
    <div>
      <label htmlFor={id} className="form-label fw-semibold">
        {label}
      </label>
      <select
        id={id}
        className="form-select"
        value={value}
        onChange={(e) => {
          onChange(e.target.value);
        }}
      >
        <option value="">{allLabel}</option>
        {options.map((o) => (
          <option key={o.id} value={o.id} disabled={o.starshipCount === 0 && o.id !== value}>
            {o.name} ({o.starshipCount})
          </option>
        ))}
      </select>
    </div>
  );
}
