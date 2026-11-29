package planner

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Neiz-Kap/smart-laundry/internal/care"
)

const (
	ivan = int64(1)
	liya = int64(2)
)

func lbl(temp int, mode care.WashMode, bleach care.Bleach, tumble care.Tumble, natural care.NaturalDry, iron int) care.Label {
	return care.Label{
		Wash:         care.Wash{MaxTempC: temp, Mode: mode},
		Bleach:       bleach,
		Dry:          care.Dry{Tumble: tumble, Natural: natural},
		IronMax:      iron,
		Professional: care.Professional{DryCleanAllowed: true, WetCleanAllowed: true},
	}.Normalize()
}

type itemOpt func(*Item)

func withPrint(it *Item)  { it.HasPrint = true }
func withBleeds(it *Item) { it.Bleeds = true }
func owner(id int64) itemOpt {
	return func(it *Item) { it.OwnerID = id }
}
func weight(g int) itemOpt {
	return func(it *Item) { it.WeightG = g }
}
func fabric(f care.Fabric) itemOpt {
	return func(it *Item) { it.Fabric = f }
}
func method(m care.Method) itemOpt {
	return func(it *Item) { it.Method = m }
}
func category(c care.Category) itemOpt {
	return func(it *Item) { it.Category = c }
}

func mk(id int64, name string, color care.ColorGroup, l care.Label, opts ...itemOpt) Item {
	it := Item{
		ID: id, Name: name, OwnerID: ivan, Category: care.CategoryOther, Color: color,
		Fabric: care.FabricCotton, Method: care.MethodMachine, WeightG: 300, Label: l,
	}
	for _, o := range opts {
		o(&it)
	}
	return it
}

func machine() Machine {
	ps := TypicalPrograms()
	for i := range ps {
		ps[i].ID = int64(i + 1)
	}
	return Machine{ID: 10, Name: "Bosch", CapacityKg: 6, Programs: ps}
}

func handMachine() Machine {
	return Machine{ID: 11, Name: "Ручная стирка", HandWash: true}
}

func mustPlan(t *testing.T, items []Item, m Machine, s Strategy, opts ...Options) Result {
	t.Helper()
	var o Options
	if len(opts) > 0 {
		o = opts[0]
	}
	res, err := PlanWith(items, m, s, o)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	return res
}

// Fixtures from the owner's case.
func fixturePolo() Item {
	return mk(1, "Поло FILA", care.ColorDark, lbl(30, care.ModeMild, care.BleachNone, care.TumbleNone, care.DryLine, care.IronMedium),
		withPrint, owner(ivan), category(care.CategoryPolo), weight(250))
}

func fixtureBriefs() Item {
	return mk(2, "Чёрное бельё Лии", care.ColorDark, lbl(40, care.ModeNormal, care.BleachNonChlorine, care.TumbleLow, care.DryLine, care.IronNone),
		owner(liya), category(care.CategoryUnderwear), weight(80))
}

func loadOf(res Result, id int64) (Load, int) {
	for i, l := range res.Loads {
		if slices.Contains(l.ItemIDs, id) {
			return l, i
		}
	}
	return Load{}, -1
}

func TestOwnersCaseOneDarkLoad(t *testing.T) {
	for _, s := range []Strategy{StrategyBalanced, StrategyMinimum} {
		t.Run(string(s), func(t *testing.T) {
			res := mustPlan(t, []Item{fixtureBriefs(), fixturePolo()}, machine(), s)
			if len(res.Loads) != 1 {
				t.Fatalf("want 1 load, got %d: %+v", len(res.Loads), res.Loads)
			}
			l := res.Loads[0]
			if l.Color != care.ColorDark || l.TempC != 30 || l.Mode != care.ModeMild {
				t.Fatalf("load = %s %d° %s", l.Color, l.TempC, l.Mode)
			}
			if !reflect.DeepEqual(l.ItemIDs, []int64{1, 2}) {
				t.Fatalf("items = %v", l.ItemIDs)
			}
			if l.LimitingItemID != 1 {
				t.Fatalf("limiting = %d", l.LimitingItemID)
			}
			if !strings.HasPrefix(l.Rationale, "Ограничение задаёт «Поло FILA»: 30°, деликатная, без барабана") {
				t.Fatalf("rationale = %q", l.Rationale)
			}
			if !strings.Contains(l.Rationale, "экономим воду") {
				t.Fatalf("rationale should mention shared load: %q", l.Rationale)
			}
			if l.Program == nil || l.Program.Name != "Деликатная" {
				t.Fatalf("program = %+v", l.Program)
			}
			if l.SpinRPM != 800 {
				t.Fatalf("spin = %d", l.SpinRPM)
			}
		})
	}
}

func TestNotWashableSeparated(t *testing.T) {
	blazer := mk(1, "Пиджак", care.ColorDark, lbl(care.TempNone, care.ModeDoNotWash, care.BleachNone, care.TumbleNone, care.DryLine, 1),
		method(care.MethodSteamOnly))
	coat := mk(2, "Пальто", care.ColorDark, lbl(30, care.ModeMild, care.BleachNone, care.TumbleNone, care.DryLine, 1),
		method(care.MethodDryClean))
	silk := mk(3, "Шёлковый платок", care.ColorLight, lbl(care.TempNone, care.ModeDoNotWash, care.BleachNone, care.TumbleNone, care.DryLine, 1))
	noProf := silk
	noProf.ID, noProf.Name = 4, "Кашемир"
	noProf.Label.Professional.DryCleanAllowed = false
	tee := mk(5, "Футболка", care.ColorWhite, lbl(40, care.ModeNormal, care.BleachAny, care.TumbleLow, care.DryLine, 2))

	res := mustPlan(t, []Item{tee, silk, coat, blazer, noProf}, machine(), StrategyBalanced)
	if len(res.Loads) != 1 || !reflect.DeepEqual(res.Loads[0].ItemIDs, []int64{5}) {
		t.Fatalf("loads = %+v", res.Loads)
	}
	if len(res.NotWashable) != 4 {
		t.Fatalf("not washable = %+v", res.NotWashable)
	}
	want := map[int64]string{1: "отпаривател", 2: "химчистк", 3: "химчистк", 4: "отпаривател"}
	for i, nw := range res.NotWashable {
		if nw.ItemID != int64(i+1) {
			t.Fatalf("not washable must be sorted by id: %+v", res.NotWashable)
		}
		if !strings.Contains(nw.Recommendation, want[nw.ItemID]) {
			t.Errorf("item %d recommendation %q", nw.ItemID, nw.Recommendation)
		}
	}
}

func TestColorGroupsNeverMix(t *testing.T) {
	l := lbl(40, care.ModeNormal, care.BleachNonChlorine, care.TumbleLow, care.DryLine, 2)
	items := []Item{
		mk(1, "Белая", care.ColorWhite, l), mk(2, "Светлая", care.ColorLight, l),
		mk(3, "Тёмная", care.ColorDark, l), mk(4, "Цветная", care.ColorColored, l),
		mk(5, "Белая 2", care.ColorWhite, l), mk(6, "Тёмная 2", care.ColorDark, l),
	}
	for _, s := range Strategies {
		res := mustPlan(t, items, machine(), s)
		if len(res.Loads) != 4 {
			t.Fatalf("%s: want 4 loads, got %d", s, len(res.Loads))
		}
		byID := map[int64]Item{}
		for _, it := range items {
			byID[it.ID] = it
		}
		for _, load := range res.Loads {
			for _, id := range load.ItemIDs {
				if byID[id].Color != load.Color {
					t.Fatalf("%s: item %d (%s) in %s load", s, id, byID[id].Color, load.Color)
				}
			}
		}
		order := []care.ColorGroup{}
		for _, load := range res.Loads {
			order = append(order, load.Color)
		}
		if !reflect.DeepEqual(order, care.ColorGroups) {
			t.Fatalf("loads must follow color order: %v", order)
		}
	}
}

func TestBleedingItems(t *testing.T) {
	l := lbl(40, care.ModeNormal, care.BleachNone, care.TumbleLow, care.DryLine, 2)
	jeans := mk(1, "Новые джинсы", care.ColorDark, l, withBleeds)
	redTee := mk(2, "Красная футболка", care.ColorColored, l, withBleeds)
	black := mk(3, "Чёрная футболка", care.ColorDark, l)

	for _, s := range []Strategy{StrategyQuality, StrategyBalanced} {
		res := mustPlan(t, []Item{jeans, redTee, black}, machine(), s)
		for _, load := range res.Loads {
			if slices.Contains(load.ItemIDs, 1) || slices.Contains(load.ItemIDs, 2) {
				if !load.Bleeds || slices.Contains(load.ItemIDs, 3) {
					t.Fatalf("%s: bleeding item mixed: %+v", s, load)
				}
				if !slices.Contains(load.PreTreatment, "Положите салфетку-ловушку цвета") {
					t.Fatalf("%s: color catcher missing: %v", s, load.PreTreatment)
				}
			}
		}
		if len(res.Loads) != 3 {
			t.Fatalf("%s: want 3 loads (dark, dark bleeding, colored bleeding), got %d", s, len(res.Loads))
		}
	}

	res := mustPlan(t, []Item{jeans, redTee, black}, machine(), StrategyMinimum)
	if len(res.Loads) != 1 {
		t.Fatalf("minimum: want everything in one dark load, got %+v", res.Loads)
	}
	load := res.Loads[0]
	if load.Color != care.ColorDark || load.Bleeds {
		t.Fatalf("minimum: load = %+v", load)
	}
	warnings := strings.Join(load.Warnings, "\n")
	if !strings.Contains(warnings, "«Новые джинсы» может линять") || !strings.Contains(warnings, "«Красная футболка» может линять") ||
		!strings.Contains(warnings, "салфетку-ловушку цвета") {
		t.Fatalf("minimum: warnings = %v", load.Warnings)
	}
}

func TestLoadSettingsAreStrictestMerge(t *testing.T) {
	a := mk(1, "A", care.ColorLight, lbl(40, care.ModeMild, care.BleachAny, care.TumbleNormal, care.DryLine, 3))
	b := mk(2, "B", care.ColorLight, lbl(60, care.ModeNormal, care.BleachNonChlorine, care.TumbleLow, care.DryDrip, 2))
	c := mk(3, "C", care.ColorLight, lbl(40, care.ModeNormal, care.BleachAny, care.TumbleNone, care.DryLine, 1))
	res := mustPlan(t, []Item{a, b, c}, machine(), StrategyMinimum)
	if len(res.Loads) != 1 {
		t.Fatalf("loads = %d", len(res.Loads))
	}
	l := res.Loads[0]
	want := care.MergeAll(a.Label, b.Label, c.Label)
	if !reflect.DeepEqual(l.Label, want) {
		t.Fatalf("label = %+v, want %+v", l.Label, want)
	}
	if l.TempC != 40 || l.Mode != care.ModeMild || l.Label.Bleach != care.BleachNonChlorine ||
		l.Label.Dry.Tumble != care.TumbleNone || l.Label.IronMax != 1 {
		t.Fatalf("unexpected settings %+v", l)
	}
	if l.SpinRPM != min(care.ModeMild.MaxSpin(), l.Program.MaxSpin) {
		t.Fatalf("spin %d must be the minimum of mode and program", l.SpinRPM)
	}
}

// toleranceFixture: a towel (60°, normal), a polo (30°, mild) and a wool
// sweater (30°, very mild), all dark.
func toleranceFixture() []Item {
	return []Item{
		mk(1, "Тёмное полотенце", care.ColorDark, lbl(60, care.ModeNormal, care.BleachAny, care.TumbleNormal, care.DryLine, 3), weight(500)),
		mk(2, "Поло", care.ColorDark, lbl(30, care.ModeMild, care.BleachNone, care.TumbleNone, care.DryLine, 2), weight(250)),
		mk(3, "Шерстяной свитер", care.ColorDark, lbl(30, care.ModeVeryMild, care.BleachNone, care.TumbleNone, care.DryFlat, 1),
			weight(450), fabric(care.FabricWool)),
	}
}

func TestStrategyTolerance(t *testing.T) {
	items := toleranceFixture()
	counts := map[Strategy]int{}
	for _, s := range Strategies {
		res := mustPlan(t, items, machine(), s)
		counts[s] = len(res.Loads)
		tol := s.Tolerance()
		for _, load := range res.Loads {
			for _, id := range load.ItemIDs {
				it := items[slices.IndexFunc(items, func(it Item) bool { return it.ID == id })]
				dt, dm := downgrade(it, load.Label)
				if tol >= 0 && (dt > tol || dm > tol) {
					t.Fatalf("%s: item %d downgraded by %d/%d steps", s, id, dt, dm)
				}
			}
		}
	}
	if counts[StrategyQuality] != 2 || counts[StrategyBalanced] != 1 || counts[StrategyMinimum] != 1 {
		t.Fatalf("load counts = %v", counts)
	}
	if counts[StrategyQuality] <= counts[StrategyMinimum] {
		t.Fatal("quality must produce more loads than minimum")
	}

	// A 95° towel with a cold hand-wash item: only minimum combines them.
	hot := mk(1, "Кипятить", care.ColorWhite, lbl(95, care.ModeNormal, care.BleachAny, care.TumbleNormal, care.DryLine, 3))
	cold := mk(2, "Холодная", care.ColorWhite, lbl(care.TempCold, care.ModeVeryMild, care.BleachNone, care.TumbleNone, care.DryFlat, 1))
	if n := len(mustPlan(t, []Item{hot, cold}, machine(), StrategyBalanced).Loads); n != 2 {
		t.Fatalf("balanced: %d loads", n)
	}
	if n := len(mustPlan(t, []Item{hot, cold}, machine(), StrategyMinimum).Loads); n != 1 {
		t.Fatalf("minimum: %d loads", n)
	}
}

func TestDeterministic(t *testing.T) {
	items := append(toleranceFixture(), fixtureBriefs(), fixturePolo())
	items[3].ID, items[4].ID = 4, 5
	items = append(items,
		mk(6, "Белая рубашка", care.ColorWhite, lbl(40, care.ModeMild, care.BleachNonChlorine, care.TumbleLow, care.DryDrip, 3), withPrint),
		mk(7, "Джинсы", care.ColorDark, lbl(30, care.ModeNormal, care.BleachNone, care.TumbleLow, care.DryLine, 2), withBleeds, weight(600)),
	)
	for _, s := range Strategies {
		first := mustPlan(t, items, machine(), s, Options{HeavySoil: true})
		second := mustPlan(t, items, machine(), s, Options{HeavySoil: true})
		if !reflect.DeepEqual(first, second) {
			t.Fatalf("%s: not deterministic", s)
		}
		reversed := slices.Clone(items)
		slices.Reverse(reversed)
		if third := mustPlan(t, reversed, machine(), s, Options{HeavySoil: true}); !reflect.DeepEqual(first, third) {
			t.Fatalf("%s: depends on input order", s)
		}
	}
}

func TestValidation(t *testing.T) {
	ok := fixturePolo()
	cases := []struct {
		name  string
		items []Item
		m     Machine
		s     Strategy
	}{
		{"unknown strategy", []Item{ok}, machine(), "fastest"},
		{"zero capacity", []Item{ok}, Machine{Name: "x"}, StrategyBalanced},
		{"duplicate ids", []Item{ok, ok}, machine(), StrategyBalanced},
		{"bad color", []Item{func() Item { it := ok; it.Color = "pink"; return it }()}, machine(), StrategyBalanced},
		{"bad method", []Item{func() Item { it := ok; it.Method = "laser"; return it }()}, machine(), StrategyBalanced},
		{"bad label", []Item{func() Item { it := ok; it.Label.IronMax = 7; return it }()}, machine(), StrategyBalanced},
		{"bad program", []Item{ok}, Machine{Name: "x", CapacityKg: 5, Programs: []Program{{Name: "?", Mode: "turbo"}}}, StrategyBalanced},
	}
	for _, tc := range cases {
		if _, err := Plan(tc.items, tc.m, tc.s); err == nil {
			t.Errorf("%s: expected error", tc.name)
		}
	}
	if _, err := Plan(nil, handMachine(), StrategyQuality); err != nil {
		t.Errorf("hand machine without capacity must be valid: %v", err)
	}
	res, err := Plan(nil, machine(), StrategyQuality)
	if err != nil || res.Loads == nil || res.NotWashable == nil || len(res.Loads) != 0 {
		t.Errorf("empty plan: %+v, %v", res, err)
	}
}
