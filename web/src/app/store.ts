import { configureStore } from "@reduxjs/toolkit";
import { setupListeners } from "@reduxjs/toolkit/query";
import { catalogApi } from "../api/generated";

export function makeStore() {
  const store = configureStore({
    reducer: { [catalogApi.reducerPath]: catalogApi.reducer },
    middleware: (getDefault) => getDefault().concat(catalogApi.middleware),
  });
  setupListeners(store.dispatch);
  return store;
}
