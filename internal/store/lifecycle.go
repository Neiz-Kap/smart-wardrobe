package store

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/Neiz-Kap/smart-laundry/internal/planner"
	"github.com/Neiz-Kap/smart-laundry/internal/store/db"
)

// ErrInvalidTransition is returned for a status change the lifecycle forbids.
var ErrInvalidTransition = errors.New("invalid status transition")

// ErrNotEditable is returned when items are moved in a load that already started.
var ErrNotEditable = errors.New("load is not editable")

// ErrMachineGone is returned when a load's machine was deleted.
var ErrMachineGone = errors.New("machine of the load was deleted")

// transitions lists the allowed status changes.
var transitions = map[string][]string{
	StatusCreated: {StatusRunning, StatusCancelled},
	StatusRunning: {StatusDrying, StatusCancelled},
	StatusDrying:  {StatusDone, StatusCancelled},
}

// CanTransition reports whether a load may go from one status to another.
func CanTransition(from, to string) bool {
	return slices.Contains(transitions[from], to)
}

// SetLoadStatus moves a load along its lifecycle and applies the item
// effects: done → items clean with wear_count 0, cancelled → items dirty.
func (s *Store) SetLoadStatus(ctx context.Context, hh, id int64, to string) (Load, error) {
	var out Load
	err := s.Tx(ctx, func(q *db.Queries) error {
		cur, err := q.GetLoad(ctx, db.GetLoadParams{ID: id, HouseholdID: hh})
		if err != nil {
			return notFound(err)
		}
		if !CanTransition(cur.Status, to) {
			return fmt.Errorf("%w: %s → %s", ErrInvalidTransition, cur.Status, to)
		}
		switch to {
		case StatusDone:
			err = q.CleanLoadItems(ctx, &id)
		case StatusCancelled:
			if err = q.ReturnLoadItemsToDirty(ctx, &id); err == nil {
				err = q.MarkLoadCancelled(ctx, db.MarkLoadCancelledParams{ID: id, HouseholdID: hh})
			}
		}
		if err != nil {
			return err
		}
		if _, err := q.SetLoadStatus(ctx, db.SetLoadStatusParams{Status: to, ID: id, HouseholdID: hh}); err != nil {
			return err
		}
		out, err = getLoad(ctx, q, hh, id)
		return err
	})
	return out, err
}

// ArchiveLoad moves a load to the history. Items still in it become clean
// with wear_count 0.
func (s *Store) ArchiveLoad(ctx context.Context, hh, id int64) (Load, error) {
	var out Load
	err := s.Tx(ctx, func(q *db.Queries) error {
		cur, err := q.GetLoad(ctx, db.GetLoadParams{ID: id, HouseholdID: hh})
		if err != nil {
			return notFound(err)
		}
		if cur.Status == StatusArchived {
			return fmt.Errorf("%w: already archived", ErrInvalidTransition)
		}
		if err := q.CleanLoadItems(ctx, &id); err != nil {
			return err
		}
		if _, err := q.SetLoadStatus(ctx, db.SetLoadStatusParams{Status: StatusArchived, ID: id, HouseholdID: hh}); err != nil {
			return err
		}
		out, err = getLoad(ctx, q, hh, id)
		return err
	})
	return out, err
}

// MoveResult describes the loads touched by MoveItem.
type MoveResult struct {
	// Loads are the recomputed source (unless it became empty) and target loads.
	Loads []Load
	// DeletedLoadID is the source load removed because it became empty.
	DeletedLoadID *int64
	// Conflicts are the hard rules broken by the target load.
	Conflicts []string
}

// MoveItem moves an item from one created load to another (or to a new load
// when toID is nil) and recomputes both loads with planner.Evaluate.
func (s *Store) MoveItem(ctx context.Context, hh, fromID, itemID int64, toID *int64) (MoveResult, error) {
	var res MoveResult
	err := s.Tx(ctx, func(q *db.Queries) error {
		from, err := q.GetLoad(ctx, db.GetLoadParams{ID: fromID, HouseholdID: hh})
		if err != nil {
			return notFound(err)
		}
		if from.Status != StatusCreated {
			return ErrNotEditable
		}
		if n, err := q.RemoveLoadItem(ctx, db.RemoveLoadItemParams{LoadID: fromID, ItemID: itemID}); err != nil {
			return err
		} else if n == 0 {
			return ErrNotFound
		}

		var to db.Load
		if toID != nil {
			if *toID == fromID {
				return fmt.Errorf("%w: same load", ErrInvalidTransition)
			}
			to, err = q.GetLoad(ctx, db.GetLoadParams{ID: *toID, HouseholdID: hh})
			if err != nil {
				return notFound(err)
			}
			if to.Status != StatusCreated {
				return ErrNotEditable
			}
		} else {
			pos, err := q.NextLoadPosition(ctx, hh)
			if err != nil {
				return err
			}
			to, err = q.CreateLoad(ctx, db.CreateLoadParams{
				HouseholdID: hh, MachineID: from.MachineID, MachineName: from.MachineName, Position: pos,
				Status: StatusCreated, Strategy: from.Strategy, HeavySoil: from.HeavySoil, Mode: from.Mode,
				PlanJson: "{}",
			})
			if err != nil {
				return err
			}
		}
		if err := q.AddLoadItem(ctx, db.AddLoadItemParams{LoadID: to.ID, ItemID: itemID}); err != nil {
			return err
		}
		if err := q.PutItemInLoad(ctx, db.PutItemInLoadParams{LoadID: &to.ID, ID: itemID}); err != nil {
			return err
		}

		remaining, err := q.ListLoadItems(ctx, fromID)
		if err != nil {
			return err
		}
		if len(remaining) == 0 {
			if _, err := q.DeleteLoad(ctx, db.DeleteLoadParams{ID: fromID, HouseholdID: hh}); err != nil {
				return err
			}
			res.DeletedLoadID = &fromID
		} else {
			l, _, err := recompute(ctx, q, hh, from)
			if err != nil {
				return err
			}
			res.Loads = append(res.Loads, l)
		}
		l, conflicts, err := recompute(ctx, q, hh, to)
		if err != nil {
			return err
		}
		res.Loads = append(res.Loads, l)
		res.Conflicts = conflicts
		return nil
	})
	return res, err
}

// recompute re-evaluates a load from its current items and stores the new
// plan; conflicts are kept in the plan warnings.
func recompute(ctx context.Context, q *db.Queries, hh int64, row db.Load) (Load, []string, error) {
	if row.MachineID == nil {
		return Load{}, nil, ErrMachineGone
	}
	m, err := q.GetMachine(ctx, db.GetMachineParams{ID: *row.MachineID, HouseholdID: hh})
	if err != nil {
		return Load{}, nil, notFound(err)
	}
	programs, err := q.ListPrograms(ctx, m.ID)
	if err != nil {
		return Load{}, nil, err
	}
	items, err := q.ListLoadItems(ctx, row.ID)
	if err != nil {
		return Load{}, nil, err
	}
	plan, conflicts := planner.Evaluate(
		PlannerItems(items, nil),
		PlannerMachine(Machine{Machine: m, Programs: programs}),
		planner.Strategy(row.Strategy),
		planner.Options{HeavySoil: row.HeavySoil},
	)
	plan.Warnings = slices.Concat(conflicts, plan.Warnings)
	planJSON, err := encodePlan(plan)
	if err != nil {
		return Load{}, nil, err
	}
	updated, err := q.UpdateLoadPlan(ctx, db.UpdateLoadPlanParams{
		ProgramName: programName(plan), TempC: int64(plan.TempC), Mode: string(plan.Mode), SpinRpm: int64(plan.SpinRPM),
		HandWash: plan.HandWash, PlanJson: planJSON, Rationale: plan.Rationale, ID: row.ID, HouseholdID: hh,
	})
	if err != nil {
		return Load{}, nil, err
	}
	l, err := decodeLoad(updated, items)
	if conflicts == nil {
		conflicts = []string{}
	}
	return l, conflicts, err
}
