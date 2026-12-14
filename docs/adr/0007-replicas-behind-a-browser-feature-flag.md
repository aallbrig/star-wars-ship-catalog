# Replicas sit behind a browser-only feature flag

3D Replicas exist for only a few Starships, and their quality varies, so they are opt-in and the
Picture stays the default. The flag is a few lines of client code: off until a link with
`?flags=ship-replicas` turns it on, remembered in localStorage, shown in the footer (and in the
ship's details, which cover the footer on phones). No flag service: there is one flag, one
audience and nothing to roll out gradually; a service would cost more than it buys.

Replicas come from two places. Freely licensed models (CC-BY 3.0, Poly Pizza) are chosen by hand
by comparing each candidate's render to the Starship's Picture, then fetched at ingest like
Pictures (ADR 0006), never committed, and credited. Where no free model exists we build one in
code from the Picture; the earlier lesson (ADR 0006) is to compare the result to the Picture
before shipping it, and to leave a Starship without a Replica rather than ship a poor one.
