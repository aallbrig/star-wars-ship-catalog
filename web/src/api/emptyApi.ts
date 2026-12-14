import { createApi, fetchBaseQuery } from "@reduxjs/toolkit/query/react";
import type { BaseQueryFn, FetchArgs, FetchBaseQueryError } from "@reduxjs/toolkit/query/react";

// An absolute base: fetch outside a browser (tests) cannot resolve a relative URL. Requests are
// same-origin: the gateway (or Vite's proxy in development) routes /api to the API service and
// the session cookie rides along.
const rawBaseQuery = fetchBaseQuery({
  baseUrl: `${window.location.origin}/api`,
  credentials: "same-origin",
});

// The gateway answers 401 once the session has ended; send the user back through sign-in and
// return them to the same page afterwards.
function signInAgain() {
  window.location.assign(
    `/oauth2/start?rd=${encodeURIComponent(window.location.pathname + window.location.search)}`,
  );
}

const baseQuery: BaseQueryFn<string | FetchArgs, unknown, FetchBaseQueryError> = async (
  args,
  api,
  extra,
) => {
  const result = await rawBaseQuery(args, api, extra);
  if (result.error?.status === 401) {
    signInAgain();
  }
  return result;
};

export const emptyApi = createApi({
  reducerPath: "catalogApi",
  baseQuery,
  endpoints: () => ({}),
});
