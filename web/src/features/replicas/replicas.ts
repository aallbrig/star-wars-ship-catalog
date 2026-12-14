import type { Starship } from "../../api/generated";

interface ReplicaCredit {
  text: string;
  href: string | null;
}

export type Replica =
  | { kind: "gltf"; url: string; credit: ReplicaCredit }
  | { kind: "built"; id: BuiltReplicaId; credit: ReplicaCredit };

// Hand-built in code, modelled on the Starship's reference picture, where no free model exists.
const BUILT_REPLICAS = {
  "9": "Death Star",
  "13": "TIE Advanced x1",
} as const;

export type BuiltReplicaId = keyof typeof BUILT_REPLICAS;

function isBuilt(id: string): id is BuiltReplicaId {
  return Object.hasOwn(BUILT_REPLICAS, id);
}

export function replicaFor(starship: Starship): Replica | null {
  if (starship.replica !== null) {
    const r = starship.replica;
    return {
      kind: "gltf",
      url: r.url,
      credit: {
        text: `“${r.title}” by ${r.creator} (${r.license}), via Poly Pizza`,
        href: r.sourceUrl,
      },
    };
  }
  if (isBuilt(starship.id)) {
    return {
      kind: "built",
      id: starship.id,
      credit: { text: "Built for this catalog from its reference picture", href: null },
    };
  }
  return null;
}
