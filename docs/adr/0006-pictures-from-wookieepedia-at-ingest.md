# Pictures come from Wookieepedia at ingest, through a hand-checked map

SWAPI has no images. We first drew procedural 3D ships from each Starship's data, to avoid
using anyone's art; they looked nothing like the ships fans know, which undercut the whole
experience. Ingest now fetches each Starship's lead picture from Wookieepedia (the MediaWiki
`pageimages` API, plain HTTP like the SWAPI adapter) and stores it in SQLite beside the
catalog; the API serves it and each picture links back to its article.

- **Hand-checked map, not search.** Searching by name or model picked a novel for the Death
  Star, a disambiguation page for the Executor and Legends articles elsewhere. A map from SWAPI
  uid to canon article, pinned by a test over all 36 Starships, gets every one right.
- **Fetched at runtime, never committed.** The repo stays free of third-party images; this is a
  non-commercial fan project and credits every picture.
- **Best effort.** A picture that cannot be fetched is skipped and an earlier copy kept; ingest
  never fails over a picture, and the UI shows a ship without one cleanly.
