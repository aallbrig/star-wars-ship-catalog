import type { Starship } from "../api/generated";

export function starship(overrides: Partial<Starship> = {}): Starship {
  return {
    id: "10",
    name: "Millennium Falcon",
    model: "YT-1300 light freighter",
    starshipClass: "Light freighter",
    manufacturers: [
      { id: "corellian-engineering-corporation", name: "Corellian Engineering Corporation" },
    ],
    manufacturerCredit: "Corellian Engineering Corporation",
    crew: { min: 4, max: 4 },
    passengers: { min: 6, max: 6 },
    costInCredits: 100000,
    lengthMeters: 34.37,
    hyperdriveRating: 0.5,
    picture: {
      url: "/api/starships/10/picture",
      creditTitle: "Millennium Falcon",
      creditUrl: "https://starwars.fandom.com/wiki/Millennium_Falcon",
    },
    replica: null,
    factions: [{ id: "rebel-alliance", name: "Rebel Alliance" }],
    ...overrides,
  };
}
