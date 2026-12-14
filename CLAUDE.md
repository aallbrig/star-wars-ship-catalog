# developer_town_interview

DeveloperTown take-home: an authenticated web app listing SWAPI (swapi.tech) Starships in a
`<table>`, filterable by Manufacturer via a `<select>`. .NET 10 BFF + React/TypeScript (Vite).
The browser talks only to the BFF; only the BFF calls swapi.tech. No SWAPI client libraries.

## Working here

- `task ci` is the full gate (also the pre-push hook); `task dev` opens the tmuxinator session.
- `main` is protected by a hook: branch, open a PR, merge with `task pr:merge -- N`.
- Use the vocabulary in `GLOSSARY.md`; decisions live in `docs/adr/`.

## Agent skills

### Issue tracker

Issues and specs live in GitHub Issues on `aallbrig/developer_town_interview`, via `gh`. See `docs/agents/issue-tracker.md`.

### Domain docs

Single-context: one root `GLOSSARY.md` plus `docs/adr/`. See `docs/agents/domain.md`.
