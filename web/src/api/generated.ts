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
          },
        }),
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
  /** status 200 The matching Starships, ordered by name. */ StarshipList;
export type ListStarshipsApiArg = {
  /** A Manufacturer id; omit it for every Starship. */
  manufacturer?: ManufacturerId;
};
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
  useListManufacturersQuery,
  useGetCurrentUserQuery,
  useGetHealthQuery,
} = injectedRtkApi;
