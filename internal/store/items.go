package store

import (
	"context"

	"github.com/Neiz-Kap/smart-laundry/internal/care"
	"github.com/Neiz-Kap/smart-laundry/internal/planner"
	"github.com/Neiz-Kap/smart-laundry/internal/store/db"
)

// Item states.
const (
	StateClean  = "clean"
	StateDirty  = "dirty"
	StateInLoad = "in_load"
)

// GetItem returns an item of household hh.
func (s *Store) GetItem(ctx context.Context, hh, id int64) (db.Item, error) {
	it, err := s.Q.GetItem(ctx, db.GetItemParams{ID: id, HouseholdID: hh})
	return it, notFound(err)
}

// DeleteItem deletes an item of household hh.
func (s *Store) DeleteItem(ctx context.Context, hh, id int64) error {
	n, err := s.Q.DeleteItem(ctx, db.DeleteItemParams{ID: id, HouseholdID: hh})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ItemLabel extracts the care label of an item row.
func ItemLabel(it db.Item) care.Label {
	return care.Label{
		Wash:    care.Wash{MaxTempC: int(it.WashMaxTempC), Mode: care.WashMode(it.WashMode)},
		Bleach:  care.Bleach(it.Bleach),
		Dry:     care.Dry{Tumble: care.Tumble(it.Tumble), Natural: care.NaturalDry(it.NaturalDry), Shade: it.DryShade},
		IronMax: int(it.IronMax),
		Professional: care.Professional{
			DryCleanAllowed: it.DryCleanAllowed,
			WetCleanAllowed: it.WetCleanAllowed,
		},
	}
}

// PlannerItem converts an item row into planner input.
func PlannerItem(it db.Item, ownerName string) planner.Item {
	return planner.Item{
		ID:        it.ID,
		Name:      it.Name,
		OwnerID:   it.OwnerID,
		OwnerName: ownerName,
		Category:  care.Category(it.Category),
		Color:     care.ColorGroup(it.Color),
		Fabric:    care.Fabric(it.Fabric),
		HasPrint:  it.HasPrint,
		Bleeds:    it.Bleeds,
		Method:    care.Method(it.CareMethod),
		WeightG:   int(it.WeightG),
		Label:     ItemLabel(it),
	}
}

// PlannerItems converts rows using the household's user names.
func PlannerItems(items []db.Item, owners map[int64]string) []planner.Item {
	out := make([]planner.Item, len(items))
	for i, it := range items {
		out[i] = PlannerItem(it, owners[it.OwnerID])
	}
	return out
}
