import { emptyApi as api } from "./emptyApi";
export const addTagTypes = ["starships", "session", "ops"] as const;
const injectedRtkApi = api
  .enhanceEndpoints({
    addTagTypes,
  })
  .injectEndpoints({
    endpoints: (build) => ({
      listStarships: build.query<ListStarshipsApiResponse, ListStarshipsApiArg>({
        query: (queryArg) => ({
          url: `/starships`,
          params: {
            q: queryArg.q,
            manufacturer: queryArg.manufacturer,
            faction: queryArg.faction,
            type: queryArg["type"],
            size: queryArg.size,
            sort: queryArg.sort,
            order: queryArg.order,
          },
        }),
        providesTags: ["starships"],
      }),
      getStarshipPicture: build.query<GetStarshipPictureApiResponse, GetStarshipPictureApiArg>({
        query: (queryArg) => ({ url: `/starships/${queryArg.id}/picture` }),
        providesTags: ["starships"],
      }),
      getStarshipReplica: build.query<GetStarshipReplicaApiResponse, GetStarshipReplicaApiArg>({
        query: (queryArg) => ({ url: `/starships/${queryArg.id}/replica` }),
        providesTags: ["starships"],
      }),
      getCurrentUser: build.query<GetCurrentUserApiResponse, GetCurrentUserApiArg>({
        query: () => ({ url: `/me` }),
        providesTags: ["session"],
      }),
      getHealth: build.query<GetHealthApiResponse, GetHealthApiArg>({
        query: () => ({ url: `/health` }),
        providesTags: ["ops"],
      }),
    }),
    overrideExisting: false,
  });
export { injectedRtkApi as catalogApi };
export type ListStarshipsApiResponse =
  /** status 200 The matching Starships in the requested order (ties by length, then name), and the facet counts. */ StarshipList;
export type ListStarshipsApiArg = {
  /** Text in the Starship's name or model, case ignored. */
  q?: string;
  /** A Manufacturer id; omit it for every Manufacturer. */
  manufacturer?: ManufacturerId;
  /** A Faction id; omit it for every Faction. */
  faction?: FactionId;
  /** A Type, grouping Starship classes. */
  type?: "starfighter" | "transport" | "yacht" | "cruiser" | "capital-ship" | "other";
  /** A band of lengths. */
  size?: "under-20m" | "20m-100m" | "100m-1km" | "1km-10km" | "over-10km";
  /** What to order by; length when omitted. Unknown values go last. */
  sort?: "length" | "name" | "crew" | "passengers" | "cost" | "hyperdrive";
  order?: "asc" | "desc";
};
export type GetStarshipPictureApiResponse =
  /** status 200 The picture, credited on the Starship's picture.creditUrl. */ Blob;
export type GetStarshipPictureApiArg = {
  /** The Starship's id. */
  id: string;
};
export type GetStarshipReplicaApiResponse =
  /** status 200 The replica, credited on the Starship's replica fields. */ Blob;
export type GetStarshipReplicaApiArg = {
  /** The Starship's id. */
  id: string;
};
export type GetCurrentUserApiResponse =
  /** status 200 The user the request is authenticated as. */ User;
export type GetCurrentUserApiArg = void;
export type GetHealthApiResponse =
  /** status 200 The API is up and its store is readable. */ Health;
export type GetHealthApiArg = void;
export type Option = {
  id: string;
  name: string;
  starshipCount: number;
};
export type Facets = {
  type: Option[];
  size: Option[];
  faction: Option[];
  manufacturer: Option[];
};
export type ManufacturerId = string;
export type ManufacturerRef = {
  id: ManufacturerId;
  name: string;
};
export type Range = {
  min: number;
  max: number;
};
export type FactionId = string;
export type FactionRef = {
  id: FactionId;
  name: string;
};
export type Picture = {
  /** Where to fetch the image, relative to this API's origin. */
  url: string;
  creditTitle: string;
  creditUrl: string;
};
export type Replica = {
  /** Where to fetch the glTF binary, relative to this API's origin. */
  url: string;
  title: string;
  creator: string;
  license: string;
  sourceUrl: string;
};
export type Starship = {
  /** The SWAPI uid. */
  id: string;
  name: string;
  model: string;
  starshipClass: string;
  manufacturers: ManufacturerRef[];
  /** The Manufacturer credit exactly as SWAPI publishes it. */
  manufacturerCredit: string;
  /** Null when SWAPI says unknown. */
  crew: Range | null;
  passengers: Range | null;
  costInCredits: number | null;
  lengthMeters: number | null;
  hyperdriveRating: number | null;
  /** Factions that flew the Starship, in the order they took it up. */
  factions: FactionRef[];
  /** The Starship's picture, or null when none is known. */
  picture: Picture | null;
  /** The Starship's 3D replica, or null when none is known. */
  replica: Replica | null;
};
export type StarshipList = {
  facets: Facets;
  items: Starship[];
  /** How many Starships exist before filtering. */
  total: number;
};
export type Problem = {
  type?: string;
  title: string;
  status: number;
  detail?: string;
};
export type User = {
  email: string;
  name: string;
};
export type Health = {
  status: "ok";
  /** Starships in the store. */
  starships: number;
};
export const {
  useListStarshipsQuery,
  useGetStarshipPictureQuery,
  useGetStarshipReplicaQuery,
  useGetCurrentUserQuery,
  useGetHealthQuery,
} = injectedRtkApi;
