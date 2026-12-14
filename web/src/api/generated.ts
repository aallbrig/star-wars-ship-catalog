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
            manufacturer: queryArg.manufacturer,
            faction: queryArg.faction,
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
      listFactions: build.query<ListFactionsApiResponse, ListFactionsApiArg>({
        query: () => ({ url: `/factions` }),
        providesTags: ["starships"],
      }),
      listManufacturers: build.query<ListManufacturersApiResponse, ListManufacturersApiArg>({
        query: () => ({ url: `/manufacturers` }),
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
  /** status 200 The matching Starships, smallest first (by length; unknown lengths last, then by name). */ StarshipList;
export type ListStarshipsApiArg = {
  /** A Manufacturer id; omit it for every Manufacturer. */
  manufacturer?: ManufacturerId;
  /** A Faction id; omit it for every Faction. Combines with manufacturer. */
  faction?: FactionId;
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
export type ListFactionsApiResponse = /** status 200 Factions, most Starships first. */ FactionList;
export type ListFactionsApiArg = void;
export type ListManufacturersApiResponse =
  /** status 200 Manufacturers ordered by name. */ ManufacturerList;
export type ListManufacturersApiArg = void;
export type GetCurrentUserApiResponse =
  /** status 200 The user the request is authenticated as. */ User;
export type GetCurrentUserApiArg = void;
export type GetHealthApiResponse =
  /** status 200 The API is up and its store is readable. */ Health;
export type GetHealthApiArg = void;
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
export type Faction = {
  id: FactionId;
  name: string;
  starshipCount: number;
};
export type FactionList = {
  items: Faction[];
};
export type Manufacturer = {
  id: ManufacturerId;
  name: string;
  starshipCount: number;
};
export type ManufacturerList = {
  items: Manufacturer[];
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
  useListFactionsQuery,
  useListManufacturersQuery,
  useGetCurrentUserQuery,
  useGetHealthQuery,
} = injectedRtkApi;
