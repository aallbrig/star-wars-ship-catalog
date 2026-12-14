# A lightweight hexagonal core

The Go code keeps the domain (Starship, Manufacturer, the Manufacturer credit parser and the
filter use case) in a `core` package that imports nothing outside the standard library. It talks
to the world through two ports, `StarshipSource` (where Starships come from) and
`StarshipRepository` (where they are kept), with three adapters: the swapi.tech HTTP client, the
SQLite store, and the HTTP handler generated from the OpenAPI document. SWAPI's field names,
string-typed numbers and `"unknown"` values stop at the SWAPI adapter: an anti-corruption layer.

We stop there on purpose: no DI container, no separate application layer, no mapper per type.
A take-home has two ports' worth of outside world, and more layers would be ceremony.
