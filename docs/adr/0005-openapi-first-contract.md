# OpenAPI 3.0.3 document as the single API contract

A hand-written `openapi.yaml` is the source of truth for the API. `oapi-codegen` generates the Go
server interface and `@rtk-query/codegen-openapi` generates the typed RTK Query hooks the React
app uses; generated code is committed and a gate fails when it no longer matches the document.
The document is validated in pre-commit against the official OpenAPI 3.0 JSON Schema (committed,
so the check is offline and repeatable) and linted with Redocly.

We write 3.0.3 rather than 3.1 because `oapi-codegen`'s 3.1 support is only initial (v2.8.0), and
both generators are mature on 3.0.
