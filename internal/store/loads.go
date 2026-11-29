package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Neiz-Kap/smart-laundry/internal/planner"
	"github.com/Neiz-Kap/smart-laundry/internal/store/db"
)

// Load statuses.
const (
	StatusCreated   = "created"
	StatusRunning   = "running"
	StatusDrying    = "drying"
	StatusDone      = "done"
	StatusCancelled = "cancelled"
	StatusArchived  = "archived"
)

// ErrItemNotDirty is returned when a planned item is no longer in the basket.
var ErrItemNotDirty = errors.New("item is not dirty")

// Load is a load row with its decoded plan and its items.
type Load struct {
	db.Load
	Plan  planner.Load
	Items []db.Item
}

// NewLoad is a planned load to persist.
type NewLoad struct {
	MachineID   *int64
	MachineName string
	Strategy    planner.Strategy
	HeavySoil   bool
	Plan        planner.Load
}

func programName(p planner.Load) string {
	if p.Program == nil {
		return ""
	}
	return p.Program.Name
}

func encodePlan(p planner.Load) (string, error) {
	b, err := json.Marshal(p)
	if err != nil {
		return "", fmt.Errorf("encode plan: %w", err)
	}
	return string(b), nil
}

func decodeLoad(row db.Load, items []db.Item) (Load, error) {
	var p planner.Load
	if err := json.Unmarshal([]byte(row.PlanJson), &p); err != nil {
		return Load{}, fmt.Errorf("decode plan of load %d: %w", row.ID, err)
	}
	if items == nil {
		items = []db.Item{}
	}
	return Load{Load: row, Plan: p, Items: items}, nil
}

// CreateLoads persists planned loads with status created and moves their
// items to state in_load, all in one transaction.
func (s *Store) CreateLoads(ctx context.Context, hh int64, loads []NewLoad) ([]Load, error) {
	out := make([]Load, 0, len(loads))
	err := s.Tx(ctx, func(q *db.Queries) error {
		pos, err := q.NextLoadPosition(ctx, hh)
		if err != nil {
			return err
		}
		for i, nl := range loads {
			planJSON, err := encodePlan(nl.Plan)
			if err != nil {
				return err
			}
			row, err := q.CreateLoad(ctx, db.CreateLoadParams{
				HouseholdID: hh,
				MachineID:   nl.MachineID,
				MachineName: nl.MachineName,
				Position:    pos + int64(i),
				Status:      StatusCreated,
				Strategy:    string(nl.Strategy),
				HeavySoil:   nl.HeavySoil,
				ProgramName: programName(nl.Plan),
				TempC:       int64(nl.Plan.TempC),
				Mode:        string(nl.Plan.Mode),
				SpinRpm:     int64(nl.Plan.SpinRPM),
				HandWash:    nl.Plan.HandWash,
				PlanJson:    planJSON,
				Rationale:   nl.Plan.Rationale,
			})
			if err != nil {
				return err
			}
			loadID := row.ID
			for _, itemID := range nl.Plan.ItemIDs {
				// Claiming only dirty items inside the transaction keeps two concurrent
				// plans from putting the same item into two loads.
				n, err := q.ClaimDirtyItem(ctx, db.ClaimDirtyItemParams{LoadID: &loadID, ID: itemID, HouseholdID: hh})
				if err != nil {
					return err
				}
				if n == 0 {
					return fmt.Errorf("%w: item %d", ErrItemNotDirty, itemID)
				}
				if err := q.AddLoadItem(ctx, db.AddLoadItemParams{LoadID: loadID, ItemID: itemID}); err != nil {
					return err
				}
			}
			items, err := q.ListLoadItems(ctx, loadID)
			if err != nil {
				return err
			}
			l, err := decodeLoad(row, items)
			if err != nil {
				return err
			}
			out = append(out, l)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GetLoad returns a load of household hh with its items.
func (s *Store) GetLoad(ctx context.Context, hh, id int64) (Load, error) {
	return getLoad(ctx, s.Q, hh, id)
}

func getLoad(ctx context.Context, q *db.Queries, hh, id int64) (Load, error) {
	row, err := q.GetLoad(ctx, db.GetLoadParams{ID: id, HouseholdID: hh})
	if err != nil {
		return Load{}, notFound(err)
	}
	items, err := q.ListLoadItems(ctx, id)
	if err != nil {
		return Load{}, err
	}
	return decodeLoad(row, items)
}

// ListLoads returns the active loads (everything but archived) or, when
// archived is true, the history.
func (s *Store) ListLoads(ctx context.Context, hh int64, archived bool) ([]Load, error) {
	var rows []db.Load
	var err error
	if archived {
		rows, err = s.Q.ListArchivedLoads(ctx, hh)
	} else {
		rows, err = s.Q.ListActiveLoads(ctx, hh)
	}
	if err != nil {
		return nil, err
	}
	all, err := s.Q.ListLoadItemsForHousehold(ctx, hh)
	if err != nil {
		return nil, err
	}
	byLoad := map[int64][]db.Item{}
	for _, r := range all {
		byLoad[r.LoadItem.LoadID] = append(byLoad[r.LoadItem.LoadID], r.Item)
	}
	out := make([]Load, 0, len(rows))
	for _, row := range rows {
		l, err := decodeLoad(row, byLoad[row.ID])
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, nil
}

// DeleteLoad deletes a load. Items still sitting in it become clean with
// wear_count 0 (the household decided the load is finished).
func (s *Store) DeleteLoad(ctx context.Context, hh, id int64) error {
	return s.Tx(ctx, func(q *db.Queries) error {
		if _, err := q.GetLoad(ctx, db.GetLoadParams{ID: id, HouseholdID: hh}); err != nil {
			return notFound(err)
		}
		if err := q.CleanLoadItems(ctx, &id); err != nil {
			return err
		}
		_, err := q.DeleteLoad(ctx, db.DeleteLoadParams{ID: id, HouseholdID: hh})
		return err
	})
}
