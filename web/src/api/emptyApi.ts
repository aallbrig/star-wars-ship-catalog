import { createApi, fetchBaseQuery } from "@reduxjs/toolkit/query/react";

// The base the generated endpoints are injected into. Requests are same-origin: the gateway (or
// Vite's proxy in development) routes /api to the API service, and the session cookie rides along.
export const emptyApi = createApi({
  reducerPath: "catalogApi",
  // An absolute base: fetch outside a browser (tests) cannot resolve a relative URL.
  baseQuery: fetchBaseQuery({
    baseUrl: `${window.location.origin}/api`,
    credentials: "same-origin",
  }),
  endpoints: () => ({}),
});
