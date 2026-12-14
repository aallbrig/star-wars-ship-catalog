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

**Faction**:
A major power that flew a Starship, such as the Galactic Empire or the Rebel Alliance, read from
the Starship's encyclopedia entry. A Starship can have several. A craft a Faction stole or
captured is not that Faction's.
_Avoid_: Affiliation (the encyclopedia's raw list, which names many minor groups), side, team

**Type**:
A broad kind of Starship (Starfighter, Transport, Yacht, Cruiser, Capital ship) that groups the
encyclopedia's many fine-grained classes. A class no Type lists is Other.
_Avoid_: Class (the source's own fine-grained label), role, category

**Size**:
A band of Starship lengths, from under 20 m to over 10 km. A Starship of unknown length has none.
_Avoid_: Scale (the to-scale comparison against the fleet)

**Facet**:
One way of narrowing the catalog (Type, Size, Faction, Manufacturer) and its options, each
counted against the reader's other choices.
_Avoid_: Category, dimension

**Picture**:
A published image of a Starship, credited to the article it comes from.
_Avoid_: Image, photo, thumbnail (a thumbnail is just a small Picture)

**Replica**:
An interactive 3D model of a Starship, either a freely licensed one credited to its creator or
one built for this catalog from the Starship's Picture.
_Avoid_: Model (SWAPI's "model" is the Starship's model name), 3D model, mesh
