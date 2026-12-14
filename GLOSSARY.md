# Starship Catalog

An authenticated view over the Star Wars API's starships, narrowed by who built them.

## Language

**Starship**:
A vessel as published by SWAPI's starships resource, identified by its SWAPI uid.
_Avoid_: Ship, vessel, vehicle (SWAPI's vehicles are a different resource)

**Manufacturer**:
One company credited with building a Starship. A Starship can have several Manufacturers.
_Avoid_: Maker, builder, manufacturer string

**Manufacturer credit**:
The free-text line SWAPI publishes for a Starship naming one or more Manufacturers, e.g.
"Kuat Drive Yards, Fondor Shipyards".
_Avoid_: Manufacturer (when the raw text is meant)
