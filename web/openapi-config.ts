import type { ConfigFile } from "@rtk-query/codegen-openapi";

// RTK Query endpoints and hooks generated from the contract; regenerate with `npm run codegen`.
const config: ConfigFile = {
  schemaFile: "../contract/openapi.yaml",
  apiFile: "./src/api/emptyApi.ts",
  apiImport: "emptyApi",
  outputFile: "./src/api/generated.ts",
  exportName: "catalogApi",
  hooks: true,
  tag: true,
};

export default config;
