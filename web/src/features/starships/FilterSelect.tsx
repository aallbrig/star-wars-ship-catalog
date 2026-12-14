import { useId } from "react";

interface Option {
  id: string;
  name: string;
  starshipCount: number;
}

interface Props {
  label: string;
  allLabel: string;
  options: readonly Option[];
  value: string;
  onChange: (id: string) => void;
  disabled?: boolean;
}

export function FilterSelect({
  label,
  allLabel,
  options,
  value,
  onChange,
  disabled = false,
}: Props) {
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
        disabled={disabled}
        onChange={(e) => {
          onChange(e.target.value);
        }}
      >
        <option value="">{allLabel}</option>
        {options.map((o) => (
          <option key={o.id} value={o.id}>
            {o.name} ({o.starshipCount})
          </option>
        ))}
      </select>
    </div>
  );
}
