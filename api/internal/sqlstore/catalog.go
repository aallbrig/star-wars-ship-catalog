package sqlstore

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/aallbrig/developer_town_interview/api/internal/core"
)

// ReplaceCatalog swaps the domain tables for starships in one transaction and records the counts
// on ingest run runID.
func (s *Store) ReplaceCatalog(ctx context.Context, runID int64, starships []core.Starship) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer rollback(tx)
	for _, stmt := range []string{
		`DELETE FROM starship_manufacturers`, `DELETE FROM starship_factions`, `DELETE FROM starships`,
		`DELETE FROM manufacturers`, `DELETE FROM factions`,
	} {
		_, err = tx.ExecContext(ctx, stmt)
		if err != nil {
			return fmt.Errorf("clear catalog: %w", err)
		}
	}
	manufacturers := map[core.ManufacturerID]struct{}{}
	factions := map[core.FactionID]struct{}{}
	for _, st := range starships {
		err = insertStarship(ctx, tx, st, manufacturers)
		if err != nil {
			return err
		}
		err = linkFactions(ctx, tx, st, factions)
		if err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx,
		`UPDATE ingest_runs SET finished_at = ?, starships = ?, manufacturers = ? WHERE id = ?`,
		time.Now().UTC().Format(time.RFC3339), len(starships), len(manufacturers), runID)
	if err != nil {
		return fmt.Errorf("finish run: %w", err)
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("commit catalog: %w", err)
	}

	return nil
}

func insertStarship(
	ctx context.Context, tx *sql.Tx, st core.Starship, seen map[core.ManufacturerID]struct{},
) error {
	crewMin, crewMax := rangeColumns(st.Crew)
	paxMin, paxMax := rangeColumns(st.Passengers)
	_, err := tx.ExecContext(ctx, `INSERT INTO starships (id, name, model, class, manufacturer_credit,
		crew_min, crew_max, passengers_min, passengers_max, cost_in_credits, length_meters, hyperdrive_rating)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		st.ID, st.Name, st.Model, st.Class, st.ManufacturerCredit,
		crewMin, crewMax, paxMin, paxMax, st.CostInCredits, st.LengthMeters, st.HyperdriveRating)
	if err != nil {
		return fmt.Errorf("insert starship %s: %w", st.ID, err)
	}
	for position, m := range st.Manufacturers {
		if _, ok := seen[m.ID]; !ok {
			_, err = tx.ExecContext(ctx, `INSERT INTO manufacturers (id, name) VALUES (?, ?)`, m.ID, m.Name)
			if err != nil {
				return fmt.Errorf("insert manufacturer %s: %w", m.ID, err)
			}
			seen[m.ID] = struct{}{}
		}
		_, err = tx.ExecContext(ctx,
			`INSERT INTO starship_manufacturers (starship_id, manufacturer_id, position) VALUES (?, ?, ?)`,
			st.ID, m.ID, position)
		if err != nil {
			return fmt.Errorf("link %s to %s: %w", st.ID, m.ID, err)
		}
	}

	return nil
}

func linkFactions(ctx context.Context, tx *sql.Tx, st core.Starship, seen map[core.FactionID]struct{}) error {
	for position, f := range st.Factions {
		if _, ok := seen[f.ID]; !ok {
			_, err := tx.ExecContext(ctx, `INSERT INTO factions (id, name) VALUES (?, ?)`, f.ID, f.Name)
			if err != nil {
				return fmt.Errorf("insert faction %s: %w", f.ID, err)
			}
			seen[f.ID] = struct{}{}
		}
		_, err := tx.ExecContext(ctx,
			`INSERT INTO starship_factions (starship_id, faction_id, position) VALUES (?, ?, ?)`,
			st.ID, f.ID, position)
		if err != nil {
			return fmt.Errorf("link %s to %s: %w", st.ID, f.ID, err)
		}
	}

	return nil
}

func rangeColumns(r *core.Range) (*int64, *int64) {
	if r == nil {
		return nil, nil
	}

	return &r.Min, &r.Max
}

type replicaColumns struct {
	title, creator, license, sourceURL sql.NullString
}

func (r replicaColumns) toCore() *core.Replica {
	if !r.title.Valid {
		return nil
	}

	return &core.Replica{
		Title: r.title.String, Creator: r.creator.String, License: r.license.String, SourceURL: r.sourceURL.String,
	}
}

func rangeFrom(minimum, maximum sql.NullInt64) *core.Range {
	if !minimum.Valid || !maximum.Valid {
		return nil
	}

	return &core.Range{Min: minimum.Int64, Max: maximum.Int64}
}

func ptr[T any](v sql.Null[T]) *T {
	if !v.Valid {
		return nil
	}

	return &v.V
}

// Starships returns every Starship with its Manufacturers in credit order.
func (s *Store) Starships(ctx context.Context) ([]core.Starship, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT s.id, s.name, s.model, s.class, s.manufacturer_credit,
		s.crew_min, s.crew_max, s.passengers_min, s.passengers_max, s.cost_in_credits, s.length_meters,
		s.hyperdrive_rating, p.credit_title, p.credit_url, r.title, r.creator, r.license, r.source_url
		FROM starships s LEFT JOIN pictures p ON p.starship_id = s.id
		LEFT JOIN replicas r ON r.starship_id = s.id ORDER BY s.id`)
	if err != nil {
		return nil, fmt.Errorf("query starships: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var starships []core.Starship
	index := map[string]int{}
	for rows.Next() {
		var st core.Starship
		var crewMin, crewMax, paxMin, paxMax sql.NullInt64
		var cost sql.Null[int64]
		var length, hyperdrive sql.Null[float64]
		var creditTitle, creditURL sql.NullString
		var replica replicaColumns
		err = rows.Scan(&st.ID, &st.Name, &st.Model, &st.Class, &st.ManufacturerCredit,
			&crewMin, &crewMax, &paxMin, &paxMax, &cost, &length, &hyperdrive, &creditTitle, &creditURL,
			&replica.title, &replica.creator, &replica.license, &replica.sourceURL)
		if err != nil {
			return nil, fmt.Errorf("scan starship: %w", err)
		}
		st.Crew, st.Passengers = rangeFrom(crewMin, crewMax), rangeFrom(paxMin, paxMax)
		st.CostInCredits, st.LengthMeters, st.HyperdriveRating = ptr(cost), ptr(length), ptr(hyperdrive)
		if creditTitle.Valid && creditURL.Valid {
			st.Picture = &core.Picture{CreditTitle: creditTitle.String, CreditURL: creditURL.String}
		}
		st.Replica = replica.toCore()
		index[st.ID] = len(starships)
		starships = append(starships, st)
	}
	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("read starships: %w", err)
	}

	return s.attachManufacturers(ctx, starships, index)
}

func (s *Store) attachManufacturers(
	ctx context.Context, starships []core.Starship, index map[string]int,
) ([]core.Starship, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT sm.starship_id, m.id, m.name
		FROM starship_manufacturers sm JOIN manufacturers m ON m.id = sm.manufacturer_id
		ORDER BY sm.starship_id, sm.position`)
	if err != nil {
		return nil, fmt.Errorf("query manufacturers: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var starshipID string
		var m core.Manufacturer
		err = rows.Scan(&starshipID, &m.ID, &m.Name)
		if err != nil {
			return nil, fmt.Errorf("scan manufacturer: %w", err)
		}
		if i, ok := index[starshipID]; ok {
			starships[i].Manufacturers = append(starships[i].Manufacturers, m)
		}
	}
	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("read manufacturers: %w", err)
	}

	return s.attachFactions(ctx, starships, index)
}

func (s *Store) attachFactions(
	ctx context.Context, starships []core.Starship, index map[string]int,
) ([]core.Starship, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT sf.starship_id, f.id, f.name
		FROM starship_factions sf JOIN factions f ON f.id = sf.faction_id
		ORDER BY sf.starship_id, sf.position`)
	if err != nil {
		return nil, fmt.Errorf("query factions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var starshipID string
		var f core.Faction
		err = rows.Scan(&starshipID, &f.ID, &f.Name)
		if err != nil {
			return nil, fmt.Errorf("scan faction: %w", err)
		}
		if i, ok := index[starshipID]; ok {
			starships[i].Factions = append(starships[i].Factions, f)
		}
	}
	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("read factions: %w", err)
	}

	return starships, nil
}
