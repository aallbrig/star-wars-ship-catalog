# developer_town_interview

Take-home: an authenticated web app listing SWAPI (swapi.tech) Starships in a `<table>`,
filterable by Manufacturer via a `<select>`. Go API + React/TypeScript (Vite, Redux Toolkit,
RTK Query) behind an nginx gateway, all run locally with Docker Compose. An ingest job lands
SWAPI data in SQLite and maps it into our own domain; the API never calls swapi.tech per request.
No SWAPI client libraries.

## Public-safe

This repo will be made public. Treat every commit, issue, PR and comment as already public: no
secrets, no personal details, no verbatim copy of the take-home prompt, no names of people.

## Working here

- `task ci` is the full gate (also the pre-push hook); `task dev` opens the tmuxinator session.
- `main` is protected by a hook: branch, open a PR, merge with `task pr:merge -- N`.
- Use the vocabulary in `GLOSSARY.md`; decisions live in `docs/adr/`.

## Agent skills

### Issue tracker

Issues and specs live in GitHub Issues on `aallbrig/developer_town_interview`, via `gh`. See `docs/agents/issue-tracker.md`.

### Domain docs

Single-context: one root `GLOSSARY.md` plus `docs/adr/`. See `docs/agents/domain.md`.
