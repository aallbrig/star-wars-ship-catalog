import { setupServer } from "msw/node";

// Each test installs the API responses it needs with server.use(...).
export const server = setupServer();
