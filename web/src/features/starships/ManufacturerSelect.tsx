import { useId } from "react";
import type { Manufacturer } from "../../api/generated";

interface Props {
  manufacturers: readonly Manufacturer[];
  value: string;
  onChange: (id: string) => void;
  disabled?: boolean;
}

export function ManufacturerSelect({ manufacturers, value, onChange, disabled = false }: Props) {
  const id = useId();
  return (
    <div>
      <label htmlFor={id} className="form-label fw-semibold">
        Manufacturer
      </label>
      <select
        id={id}
        className="form-select"
        value={value}
        disabled={disabled}
        onChange={(e) => {
          onChange(e.target.value);
        }}
      >
        <option value="">All manufacturers</option>
        {manufacturers.map((m) => (
          <option key={m.id} value={m.id}>
            {m.name} ({m.starshipCount})
          </option>
        ))}
      </select>
    </div>
  );
}
