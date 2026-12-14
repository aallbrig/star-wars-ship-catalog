import type { MouseEvent } from "react";
import type { Starship } from "../../api/generated";
import { replicaFor } from "../replicas/replicas";
import { flagHref, setFlag, useFlag } from "./flags";

// The 3D replicas flag as a plain link (shareable as is) that also switches in place.
export function ReplicaFlagLink({ starship }: { starship: Starship | undefined }) {
  const on = useFlag("ship-replicas");
  const hasReplica = starship !== undefined && replicaFor(starship) !== null;

  const toggle = (e: MouseEvent<HTMLAnchorElement>) => {
    e.preventDefault();
    setFlag("ship-replicas", !on);
  };

  let label = "Try 3D replicas (beta)";
  if (on) {
    label = "Turn off 3D replicas";
  } else if (hasReplica) {
    label = `View the ${starship.name} in 3D (beta)`;
  }

  return (
    <a
      href={flagHref("ship-replicas", !on)}
      onClick={toggle}
      className={hasReplica && !on ? "btn btn-sm btn-primary" : "link-secondary"}
    >
      {label}
    </a>
  );
}
