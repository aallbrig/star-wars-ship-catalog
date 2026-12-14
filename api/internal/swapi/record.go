// Package swapi is the adapter for swapi.tech: it fetches Starship records over plain HTTP and
// maps them into the domain. It is the anti-corruption layer: SWAPI's field names, string-typed
// numbers and "unknown" markers stop here.
package swapi

import (
	"encoding/json"
	"fmt"
)

// Record is one Starship exactly as swapi.tech published it.
type Record struct {
	UID string
	// Properties is the record's raw "properties" object.
	Properties json.RawMessage
}

// properties is the subset of a Starship record the domain uses. Every value is a string.
type properties struct {
	Name             string `json:"name"`
	Model            string `json:"model"`
	StarshipClass    string `json:"starship_class"`
	Manufacturer     string `json:"manufacturer"`
	Crew             string `json:"crew"`
	Passengers       string `json:"passengers"`
	CostInCredits    string `json:"cost_in_credits"`
	Length           string `json:"length"`
	HyperdriveRating string `json:"hyperdrive_rating"`
}

func (r Record) decode() (properties, error) {
	var p properties
	err := json.Unmarshal(r.Properties, &p)
	if err != nil {
		return properties{}, fmt.Errorf("decode starship %s: %w", r.UID, err)
	}

	return p, nil
}

// listPage is one page of GET /api/starships?expanded=true.
type listPage struct {
	Message    string        `json:"message"`
	TotalPages int           `json:"total_pages"`
	Next       *string       `json:"next"`
	Results    []listedEntry `json:"results"`
}

type listedEntry struct {
	UID        string          `json:"uid"`
	Properties json.RawMessage `json:"properties"`
}
