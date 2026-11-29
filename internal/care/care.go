// Package care models ISO 3758 / GINETEX care labels and the strictness
// ordering used by the laundry planner ("the strictest rule wins").
package care

import (
	"fmt"
	"slices"
)

// Temperatures in °C. TempNone means "do not wash".
const (
	TempNone = 0
	TempCold = 20
)

// TempSteps are the standard wash temperature steps from the least to the
// most strict. TempNone is the strictest (do not wash).
var TempSteps = []int{95, 60, 40, 30, TempCold, TempNone}

// TempStep returns the strictness index of t within TempSteps: the index of
// the largest standard step that does not exceed t. 95 → 0, 50 → 2 (40°),
// 30 → 3, cold → 4, none → 5.
func TempStep(t int) int {
	if t <= TempNone {
		return len(TempSteps) - 1
	}
	cold := len(TempSteps) - 2
	for i, s := range TempSteps[:cold] {
		if t >= s {
			return i
		}
	}
	return cold
}

// TempLabel renders a temperature in Russian ("30°", "холодная", "не стирать").
func TempLabel(t int) string {
	switch {
	case t <= TempNone:
		return "не стирать"
	case t <= TempCold:
		return "холодная"
	default:
		return fmt.Sprintf("%d°", t)
	}
}

// WashMode is the wash process intensity. Order of strictness:
// normal < mild < very_mild < hand < do_not_wash.
type WashMode string

const (
	ModeNormal    WashMode = "normal"
	ModeMild      WashMode = "mild"
	ModeVeryMild  WashMode = "very_mild"
	ModeHand      WashMode = "hand"
	ModeDoNotWash WashMode = "do_not_wash"
)

// WashModes lists modes from the least to the most strict.
var WashModes = []WashMode{ModeNormal, ModeMild, ModeVeryMild, ModeHand, ModeDoNotWash}

// Strictness returns the position of m in WashModes, or -1 if unknown.
func (m WashMode) Strictness() int { return slices.Index(WashModes, m) }

// Valid reports whether m is a known mode.
func (m WashMode) Valid() bool { return m.Strictness() >= 0 }

// MaxSpin is the highest spin speed (rpm) appropriate for the mode.
func (m WashMode) MaxSpin() int {
	switch m {
	case ModeNormal:
		return 1200
	case ModeMild:
		return 800
	case ModeVeryMild:
		return 600
	case ModeHand:
		return 400
	default:
		return 0
	}
}

// Russian returns the mode name in Russian.
func (m WashMode) Russian() string {
	switch m {
	case ModeNormal:
		return "обычная"
	case ModeMild:
		return "деликатная"
	case ModeVeryMild:
		return "очень деликатная"
	case ModeHand:
		return "ручная"
	case ModeDoNotWash:
		return "не стирать"
	default:
		return string(m)
	}
}

// Bleach is the permitted bleaching. Order: any < non_chlorine < none.
type Bleach string

const (
	BleachAny         Bleach = "any"
	BleachNonChlorine Bleach = "non_chlorine"
	BleachNone        Bleach = "none"
)

// Bleaches lists bleach options from the least to the most strict.
var Bleaches = []Bleach{BleachAny, BleachNonChlorine, BleachNone}

// Strictness returns the position of b in Bleaches, or -1 if unknown.
func (b Bleach) Strictness() int { return slices.Index(Bleaches, b) }

// Valid reports whether b is known.
func (b Bleach) Valid() bool { return b.Strictness() >= 0 }

// Tumble is the permitted tumble drying. Order: normal < low < none.
type Tumble string

const (
	TumbleNormal Tumble = "normal"
	TumbleLow    Tumble = "low"
	TumbleNone   Tumble = "none"
)

// Tumbles lists tumble options from the least to the most strict.
var Tumbles = []Tumble{TumbleNormal, TumbleLow, TumbleNone}

// Strictness returns the position of t in Tumbles, or -1 if unknown.
func (t Tumble) Strictness() int { return slices.Index(Tumbles, t) }

// Valid reports whether t is known.
func (t Tumble) Valid() bool { return t.Strictness() >= 0 }

// NaturalDry is the natural drying method. Order: line < drip < flat
// (flat is the most careful: it keeps knitwear from stretching).
type NaturalDry string

const (
	DryLine NaturalDry = "line"
	DryDrip NaturalDry = "drip"
	DryFlat NaturalDry = "flat"
)

// NaturalDries lists natural drying from the least to the most strict.
var NaturalDries = []NaturalDry{DryLine, DryDrip, DryFlat}

// Strictness returns the position of n in NaturalDries, or -1 if unknown.
func (n NaturalDry) Strictness() int { return slices.Index(NaturalDries, n) }

// Valid reports whether n is known.
func (n NaturalDry) Valid() bool { return n.Strictness() >= 0 }

// Iron levels (dots on the iron symbol). IronNone = do not iron.
const (
	IronNone   = 0
	IronLow    = 1
	IronMedium = 2
	IronHigh   = 3
)

// Wash is the wash tub part of the label.
type Wash struct {
	// MaxTempC is the maximum temperature; TempNone means do not wash.
	MaxTempC int      `json:"max_temp_c"`
	Mode     WashMode `json:"mode"`
}

// Dry is the drying part of the label.
type Dry struct {
	Tumble  Tumble     `json:"tumble"`
	Natural NaturalDry `json:"natural"`
	// Shade means dry away from direct sunlight.
	Shade bool `json:"shade"`
}

// Professional is informative professional-care data.
type Professional struct {
	DryCleanAllowed bool `json:"dry_clean_allowed"`
	WetCleanAllowed bool `json:"wet_clean_allowed"`
}

// Label is a full care label.
type Label struct {
	Wash         Wash         `json:"wash"`
	Bleach       Bleach       `json:"bleach"`
	Dry          Dry          `json:"dry"`
	IronMax      int          `json:"iron_max"`
	Professional Professional `json:"professional"`
}

// Washable reports whether the label allows washing in water at all.
func (l Label) Washable() bool {
	return l.Wash.Mode != ModeDoNotWash && l.Wash.MaxTempC > TempNone
}

// Normalize makes the "do not wash" representation consistent: either a
// zero temperature or a do_not_wash mode implies both.
func (l Label) Normalize() Label {
	if l.Wash.Mode == ModeDoNotWash || l.Wash.MaxTempC <= TempNone {
		l.Wash.Mode = ModeDoNotWash
		l.Wash.MaxTempC = TempNone
	}
	return l
}

// Validate checks that every field holds a known value.
func (l Label) Validate() error {
	switch {
	case l.Wash.MaxTempC < 0 || l.Wash.MaxTempC > 95:
		return fmt.Errorf("температура стирки должна быть от 0 до 95, получено %d", l.Wash.MaxTempC)
	case !l.Wash.Mode.Valid():
		return fmt.Errorf("неизвестный режим стирки %q", l.Wash.Mode)
	case !l.Bleach.Valid():
		return fmt.Errorf("неизвестное значение отбеливания %q", l.Bleach)
	case !l.Dry.Tumble.Valid():
		return fmt.Errorf("неизвестное значение сушки в барабане %q", l.Dry.Tumble)
	case !l.Dry.Natural.Valid():
		return fmt.Errorf("неизвестный способ естественной сушки %q", l.Dry.Natural)
	case l.IronMax < IronNone || l.IronMax > IronHigh:
		return fmt.Errorf("уровень глажки должен быть от 0 до 3, получено %d", l.IronMax)
	}
	return nil
}

func stricter[T comparable](order []T, a, b T) T {
	if slices.Index(order, b) > slices.Index(order, a) {
		return b
	}
	return a
}

// Merge returns the strictest combination of two labels: the lowest wash
// temperature, the most delicate mode, the strictest bleach and drying, the
// lowest iron level; professional care is allowed only if both allow it.
// Merge is commutative, associative and idempotent.
func Merge(a, b Label) Label {
	a, b = a.Normalize(), b.Normalize()
	out := Label{
		Wash: Wash{
			MaxTempC: min(a.Wash.MaxTempC, b.Wash.MaxTempC),
			Mode:     stricter(WashModes, a.Wash.Mode, b.Wash.Mode),
		},
		Bleach: stricter(Bleaches, a.Bleach, b.Bleach),
		Dry: Dry{
			Tumble:  stricter(Tumbles, a.Dry.Tumble, b.Dry.Tumble),
			Natural: stricter(NaturalDries, a.Dry.Natural, b.Dry.Natural),
			Shade:   a.Dry.Shade || b.Dry.Shade,
		},
		IronMax: min(a.IronMax, b.IronMax),
		Professional: Professional{
			DryCleanAllowed: a.Professional.DryCleanAllowed && b.Professional.DryCleanAllowed,
			WetCleanAllowed: a.Professional.WetCleanAllowed && b.Professional.WetCleanAllowed,
		},
	}
	return out.Normalize()
}

// MergeAll merges any number of labels. It returns Lenient() for no input.
func MergeAll(labels ...Label) Label {
	out := Lenient()
	for _, l := range labels {
		out = Merge(out, l)
	}
	return out
}

// Lenient is the identity element of Merge: the least strict label.
func Lenient() Label {
	return Label{
		Wash:         Wash{MaxTempC: 95, Mode: ModeNormal},
		Bleach:       BleachAny,
		Dry:          Dry{Tumble: TumbleNormal, Natural: DryLine},
		IronMax:      IronHigh,
		Professional: Professional{DryCleanAllowed: true, WetCleanAllowed: true},
	}
}
