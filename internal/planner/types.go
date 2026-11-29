// Package planner splits dirty items into compatible laundry loads.
//
// It is a pure, deterministic algorithm: no database, no HTTP, no clock and no
// randomness. The same input always produces a deep-equal output.
package planner

import (
	"fmt"
	"slices"

	"github.com/Neiz-Kap/smart-laundry/internal/care"
)

// Strategy controls how much a load may be "downgraded" (washed colder or
// more gently) relative to what an item allows.
type Strategy string

const (
	// StrategyQuality allows at most 1 step of downgrade per dimension.
	StrategyQuality Strategy = "quality"
	// StrategyBalanced allows at most 2 steps.
	StrategyBalanced Strategy = "balanced"
	// StrategyMinimum allows any downgrade to minimise the number of loads.
	StrategyMinimum Strategy = "minimum"
)

// Strategies lists all strategies.
var Strategies = []Strategy{StrategyQuality, StrategyBalanced, StrategyMinimum}

// Valid reports whether s is known.
func (s Strategy) Valid() bool { return slices.Contains(Strategies, s) }

// Tolerance is the maximum allowed downgrade in steps for both temperature
// and wash mode. It is negative for "unlimited".
func (s Strategy) Tolerance() int {
	switch s {
	case StrategyQuality:
		return 1
	case StrategyBalanced:
		return 2
	default:
		return -1
	}
}

// Item is a garment to wash.
type Item struct {
	ID        int64
	Name      string
	OwnerID   int64
	OwnerName string
	Category  care.Category
	Color     care.ColorGroup
	Fabric    care.Fabric
	HasPrint  bool
	Bleeds    bool
	Method    care.Method
	// WeightG is the dry weight in grams; 0 means "use the category default".
	WeightG int
	Label   care.Label
}

func (it Item) weight() int {
	if it.WeightG > 0 {
		return it.WeightG
	}
	if d, ok := care.CategoryDefaults(it.Category); ok {
		return d.WeightG
	}
	d, _ := care.CategoryDefaults(care.CategoryOther)
	return d.WeightG
}

func (it Item) quotedName() string {
	if it.Name == "" {
		return fmt.Sprintf("«вещь #%d»", it.ID)
	}
	return "«" + it.Name + "»"
}

// ProgramMode is the mechanical intensity of a machine program.
type ProgramMode string

const (
	ProgramNormal   ProgramMode = "normal"
	ProgramMild     ProgramMode = "mild"
	ProgramVeryMild ProgramMode = "very_mild"
	ProgramWool     ProgramMode = "wool"
	ProgramHand     ProgramMode = "hand"
	ProgramSport    ProgramMode = "sport"
	ProgramQuick    ProgramMode = "quick"
)

// ProgramModes lists all program modes.
var ProgramModes = []ProgramMode{
	ProgramNormal, ProgramMild, ProgramVeryMild, ProgramWool, ProgramHand, ProgramSport, ProgramQuick,
}

// Valid reports whether m is known.
func (m ProgramMode) Valid() bool { return slices.Contains(ProgramModes, m) }

// WashMode maps the program to the care wash mode it is gentle enough for.
func (m ProgramMode) WashMode() care.WashMode {
	switch m {
	case ProgramMild, ProgramSport:
		return care.ModeMild
	case ProgramVeryMild, ProgramWool:
		return care.ModeVeryMild
	case ProgramHand:
		return care.ModeHand
	default:
		return care.ModeNormal
	}
}

// Program is a washing machine program.
type Program struct {
	ID         int64       `json:"id"`
	Name       string      `json:"name"`
	MaxTempC   int         `json:"max_temp_c"`
	MaxSpin    int         `json:"max_spin"`
	Mode       ProgramMode `json:"mode"`
	HasPrewash bool        `json:"has_prewash"`
}

// Machine is a washing machine or the hand-wash pseudo machine.
type Machine struct {
	ID         int64
	Name       string
	CapacityKg float64
	// HandWash marks the "Ручная стирка" pseudo machine.
	HandWash bool
	Programs []Program
}

// Options are optional basket-level planning flags.
type Options struct {
	// HeavySoil marks the basket as heavily soiled: soaking is suggested and
	// programs with a prewash are preferred.
	HeavySoil bool
}

// Drying is the drying recommendation of a load.
type Drying struct {
	Tumble  care.Tumble     `json:"tumble"`
	Natural care.NaturalDry `json:"natural"`
	Shade   bool            `json:"shade"`
	Steps   []string        `json:"steps"`
}

// Load is one wash cycle.
type Load struct {
	// ItemIDs are sorted ascending.
	ItemIDs  []int64         `json:"item_ids"`
	Color    care.ColorGroup `json:"color"`
	Bleeds   bool            `json:"bleeds"`
	HandWash bool            `json:"hand_wash"`
	// Label is the strictest merge of all item labels.
	Label care.Label `json:"label"`
	// Program is nil for hand-wash loads and when no program fits.
	Program      *Program      `json:"program"`
	TempC        int           `json:"temp_c"`
	Mode         care.WashMode `json:"mode"`
	SpinRPM      int           `json:"spin_rpm"`
	WeightG      int           `json:"weight_g"`
	CapacityG    int           `json:"capacity_g"`
	Detergent    []string      `json:"detergent"`
	PreTreatment []string      `json:"pre_treatment"`
	Drying       Drying        `json:"drying"`
	HandSteps    []string      `json:"hand_steps"`
	Warnings     []string      `json:"warnings"`
	Rationale    string        `json:"rationale"`
	// LimitingItemID is the item that sets the strictest constraint.
	LimitingItemID int64 `json:"limiting_item_id"`
}

// NotWashable is an item that must not be washed in water.
type NotWashable struct {
	ItemID         int64  `json:"item_id"`
	Name           string `json:"name"`
	Recommendation string `json:"recommendation"`
}

// Result is the output of Plan.
type Result struct {
	Loads       []Load        `json:"loads"`
	NotWashable []NotWashable `json:"not_washable"`
}
