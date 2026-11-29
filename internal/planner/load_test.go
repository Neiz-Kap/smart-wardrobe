package planner

import (
	"slices"
	"strings"
	"testing"

	"github.com/Neiz-Kap/smart-laundry/internal/care"
)

var (
	towelLabel = lbl(60, care.ModeNormal, care.BleachAny, care.TumbleNormal, care.DryLine, 3)
	poloLabel  = lbl(30, care.ModeMild, care.BleachNone, care.TumbleNone, care.DryLine, 2)
	woolLabel  = lbl(30, care.ModeVeryMild, care.BleachNone, care.TumbleNone, care.DryFlat, 1)
	silkLabel  = lbl(30, care.ModeVeryMild, care.BleachNone, care.TumbleNone, care.DryFlat, 1)
)

func TestCapacityOverflowSplitsLoads(t *testing.T) {
	// 7 kg of towels into a 6 kg machine at a normal program → 2 loads.
	var items []Item
	for i := int64(1); i <= 7; i++ {
		items = append(items, mk(i, "Полотенце", care.ColorWhite, towelLabel, weight(1000)))
	}
	res := mustPlan(t, items, machine(), StrategyBalanced)
	if len(res.Loads) != 2 {
		t.Fatalf("want 2 loads, got %d", len(res.Loads))
	}
	total := 0
	for _, l := range res.Loads {
		if l.WeightG > 6000 || l.CapacityG != 6000 {
			t.Fatalf("load %d g / cap %d g", l.WeightG, l.CapacityG)
		}
		if len(l.Warnings) != 0 {
			t.Fatalf("unexpected warnings %v", l.Warnings)
		}
		total += len(l.ItemIDs)
	}
	if total != 7 {
		t.Fatalf("items lost: %d", total)
	}
}

func TestDelicateLoadsCappedAtHalf(t *testing.T) {
	// 4 polos of 800 g = 3.2 kg: fits 6 kg, but mild is capped at 3 kg.
	var items []Item
	for i := int64(1); i <= 4; i++ {
		items = append(items, mk(i, "Поло", care.ColorDark, poloLabel, weight(800)))
	}
	res := mustPlan(t, items, machine(), StrategyMinimum)
	if len(res.Loads) != 2 {
		t.Fatalf("want 2 loads, got %d", len(res.Loads))
	}
	for _, l := range res.Loads {
		if l.CapacityG != 3000 || l.WeightG > 3000 {
			t.Fatalf("mild load %d g / cap %d g", l.WeightG, l.CapacityG)
		}
	}
	// First-fit decreasing: heaviest first.
	mixed := []Item{
		mk(1, "a", care.ColorDark, poloLabel, weight(500)),
		mk(2, "b", care.ColorDark, poloLabel, weight(2000)),
		mk(3, "c", care.ColorDark, poloLabel, weight(1500)),
		mk(4, "d", care.ColorDark, poloLabel, weight(1000)),
	}
	res = mustPlan(t, mixed, machine(), StrategyMinimum)
	if len(res.Loads) != 2 || !slices.Equal(res.Loads[0].ItemIDs, []int64{2, 4}) || !slices.Equal(res.Loads[1].ItemIDs, []int64{1, 3}) {
		t.Fatalf("FFD packing = %v / %v", res.Loads[0].ItemIDs, res.Loads[1].ItemIDs)
	}
}

func TestWoolLoadsCappedAtHalf(t *testing.T) {
	// A wool item whose label allows a normal wash still gets the 50% cap.
	wool := mk(1, "Шерстяные носки", care.ColorDark, lbl(40, care.ModeNormal, care.BleachNone, care.TumbleNone, care.DryFlat, 1),
		fabric(care.FabricWool))
	if l := mustPlan(t, []Item{wool}, machine(), StrategyBalanced).Loads[0]; l.CapacityG != 3000 {
		t.Fatalf("wool capacity = %d", l.CapacityG)
	}
}

func TestOversizedItemWarns(t *testing.T) {
	duvet := mk(1, "Одеяло", care.ColorWhite, towelLabel, weight(7000))
	res := mustPlan(t, []Item{duvet}, machine(), StrategyBalanced)
	if len(res.Loads) != 1 || len(res.Loads[0].Warnings) != 1 || !strings.Contains(res.Loads[0].Warnings[0], "тяжелее") {
		t.Fatalf("loads = %+v", res.Loads)
	}
}

func TestDefaultWeightFromCategory(t *testing.T) {
	it := mk(1, "Джинсы", care.ColorDark, lbl(30, care.ModeNormal, care.BleachNone, care.TumbleLow, care.DryLine, 2),
		weight(0), category(care.CategoryJeans))
	res := mustPlan(t, []Item{it}, machine(), StrategyBalanced)
	if res.Loads[0].WeightG != 600 {
		t.Fatalf("weight = %d", res.Loads[0].WeightG)
	}
	it.Category = "unknown"
	if w := it.weight(); w != 300 {
		t.Fatalf("unknown category weight = %d", w)
	}
}

func TestProgramSelection(t *testing.T) {
	cases := []struct {
		name  string
		label care.Label
		heavy bool
		want  string
	}{
		{"cotton 60 normal", towelLabel, false, "Хлопок"},
		{"synthetic 40 mild prefers lowest max temp", lbl(40, care.ModeMild, care.BleachNone, care.TumbleLow, care.DryLine, 1), false, "Деликатная"},
		{"60 mild", lbl(60, care.ModeMild, care.BleachNone, care.TumbleLow, care.DryLine, 1), false, "Синтетика"},
		{"wool", woolLabel, false, "Шерсть"},
		{"hand mode", lbl(30, care.ModeHand, care.BleachNone, care.TumbleNone, care.DryFlat, 1), false, "Ручная"},
		{"40 normal avoids quick", lbl(40, care.ModeNormal, care.BleachAny, care.TumbleLow, care.DryLine, 2), false, "Хлопок"},
		{"heavy soil prefers prewash", lbl(40, care.ModeNormal, care.BleachAny, care.TumbleLow, care.DryLine, 2), true, "Хлопок"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := mustPlan(t, []Item{mk(1, "x", care.ColorLight, tc.label)}, machine(), StrategyBalanced, Options{HeavySoil: tc.heavy})
			l := res.Loads[0]
			if l.Program == nil || l.Program.Name != tc.want {
				t.Fatalf("program = %+v, want %s", l.Program, tc.want)
			}
			if l.TempC > l.Program.MaxTempC {
				t.Fatalf("temp %d above program max %d", l.TempC, l.Program.MaxTempC)
			}
			if l.Program.Mode.WashMode().Strictness() < l.Mode.Strictness() {
				t.Fatalf("program %s is harsher than %s", l.Program.Mode, l.Mode)
			}
			if len(l.HandSteps) != 0 {
				t.Fatalf("machine load must not have hand steps")
			}
		})
	}

	// Heavy soil with two otherwise equal programs picks the one with prewash.
	m := Machine{Name: "M", CapacityKg: 5, Programs: []Program{
		{ID: 1, Name: "Без предстирки", MaxTempC: 60, MaxSpin: 1200, Mode: ProgramNormal},
		{ID: 2, Name: "С предстиркой", MaxTempC: 60, MaxSpin: 1200, Mode: ProgramNormal, HasPrewash: true},
	}}
	it := mk(1, "x", care.ColorWhite, towelLabel)
	if p := mustPlan(t, []Item{it}, m, StrategyBalanced).Loads[0].Program; p.ID != 1 {
		t.Fatalf("without soil want lowest id, got %+v", p)
	}
	l := mustPlan(t, []Item{it}, m, StrategyBalanced, Options{HeavySoil: true}).Loads[0]
	if l.Program.ID != 2 || !slices.Contains(l.PreTreatment, "Включите предстирку") {
		t.Fatalf("heavy soil: program %+v, pre-treatment %v", l.Program, l.PreTreatment)
	}
}

func TestNoProgramFitsRecommendsHandWash(t *testing.T) {
	m := Machine{Name: "Старушка", CapacityKg: 5, Programs: []Program{{ID: 1, Name: "Хлопок", MaxTempC: 90, MaxSpin: 1000, Mode: ProgramNormal}}}
	silk := mk(1, "Шёлковая блузка", care.ColorLight, silkLabel, fabric(care.FabricSilk))
	l := mustPlan(t, []Item{silk}, m, StrategyBalanced).Loads[0]
	if l.Program != nil {
		t.Fatalf("program must be nil, got %+v", l.Program)
	}
	if len(l.Warnings) != 1 || !strings.Contains(l.Warnings[0], "рекомендуется ручная стирка") {
		t.Fatalf("warnings = %v", l.Warnings)
	}
	if len(l.HandSteps) == 0 || l.SpinRPM != 0 {
		t.Fatalf("hand steps = %v, spin = %d", l.HandSteps, l.SpinRPM)
	}
}

func TestHandWashMachine(t *testing.T) {
	items := []Item{
		mk(1, "Шерстяной шарф", care.ColorDark, woolLabel, fabric(care.FabricWool), weight(150)),
		fixturePolo(),
	}
	items[1].ID = 2
	res := mustPlan(t, items, handMachine(), StrategyMinimum, Options{HeavySoil: true})
	if len(res.Loads) != 1 {
		t.Fatalf("loads = %d", len(res.Loads))
	}
	l := res.Loads[0]
	if !l.HandWash || l.Program != nil || l.CapacityG != DefaultBasinG {
		t.Fatalf("load = %+v", l)
	}
	if len(l.Warnings) != 0 {
		t.Fatalf("hand-wash load must not warn about programs: %v", l.Warnings)
	}
	steps := strings.Join(l.HandSteps, "\n")
	for _, want := range []string{"не горячее 30°", "растворите средство", "30–60 минут", "не трите и не выкручивайте", "Прополощите", "Сушить горизонтально"} {
		if !strings.Contains(steps, want) {
			t.Errorf("hand steps miss %q:\n%s", want, steps)
		}
	}
	m := handMachine()
	m.CapacityKg = 1.5
	if l := mustPlan(t, items, m, StrategyMinimum).Loads[0]; l.CapacityG != 1500 ||
		!strings.Contains(strings.Join(l.HandSteps, "\n"), "10–15 минут") {
		t.Fatalf("basin capacity = %d, steps %v", l.CapacityG, l.HandSteps)
	}
	cotton := mk(3, "Хлопок", care.ColorDark, lbl(40, care.ModeNormal, care.BleachAny, care.TumbleLow, care.DryLine, 3))
	if l := mustPlan(t, []Item{cotton}, m, StrategyMinimum).Loads[0]; !strings.Contains(strings.Join(l.HandSteps, "\n"), "воротнику") {
		t.Fatalf("regular hand wash steps: %v", l.HandSteps)
	}
}

func TestHandMethodItemsSeparatedFromMachine(t *testing.T) {
	l := lbl(30, care.ModeHand, care.BleachNone, care.TumbleNone, care.DryFlat, 1)
	scarf := mk(1, "Кашемировый шарф", care.ColorDark, l, method(care.MethodHand))
	tee := mk(2, "Футболка", care.ColorDark, lbl(30, care.ModeNormal, care.BleachNone, care.TumbleLow, care.DryLine, 2))
	res := mustPlan(t, []Item{scarf, tee}, machine(), StrategyMinimum)
	if len(res.Loads) != 2 {
		t.Fatalf("loads = %d", len(res.Loads))
	}
	if res.Loads[0].HandWash || !res.Loads[1].HandWash || !slices.Equal(res.Loads[1].ItemIDs, []int64{1}) {
		t.Fatalf("machine loads first, then hand: %+v", res.Loads)
	}
}

func TestPreTreatment(t *testing.T) {
	whiteAny := lbl(60, care.ModeNormal, care.BleachAny, care.TumbleNormal, care.DryLine, 3)
	whiteOxy := lbl(60, care.ModeNormal, care.BleachNonChlorine, care.TumbleNormal, care.DryLine, 3)
	whiteNo := lbl(60, care.ModeNormal, care.BleachNone, care.TumbleNormal, care.DryLine, 3)

	pre := func(s Strategy, opts Options, items ...Item) []string {
		res := mustPlan(t, items, machine(), s, opts)
		if len(res.Loads) != 1 {
			t.Fatalf("loads = %d", len(res.Loads))
		}
		return res.Loads[0].PreTreatment
	}
	has := func(list []string, sub string) bool {
		return slices.ContainsFunc(list, func(s string) bool { return strings.Contains(s, sub) })
	}

	if p := pre(StrategyQuality, Options{}, mk(1, "a", care.ColorWhite, whiteAny), mk(2, "b", care.ColorWhite, whiteAny)); !has(p, "хлорный") {
		t.Fatalf("all allow any bleach: %v", p)
	}
	if p := pre(StrategyQuality, Options{}, mk(1, "a", care.ColorWhite, whiteAny), mk(2, "b", care.ColorWhite, whiteOxy)); !has(p, "кислородный") {
		t.Fatalf("oxygen bleach: %v", p)
	}
	if p := pre(StrategyQuality, Options{}, mk(1, "a", care.ColorWhite, whiteAny), mk(2, "b", care.ColorWhite, whiteNo)); has(p, "отбеливатель") {
		t.Fatalf("one item forbids bleach: %v", p)
	}
	if p := pre(StrategyBalanced, Options{}, mk(1, "a", care.ColorWhite, whiteAny)); has(p, "отбеливатель") {
		t.Fatalf("bleach only under quality: %v", p)
	}
	if p := pre(StrategyQuality, Options{}, mk(1, "a", care.ColorLight, whiteAny)); has(p, "отбеливатель") {
		t.Fatalf("bleach only for white: %v", p)
	}
	p := pre(StrategyMinimum, Options{HeavySoil: true}, fixturePolo(), fixtureBriefs())
	if !has(p, "Выверните наизнанку: «Поло FILA»") || !has(p, "Замочите на 30–60 минут в воде не горячее 30°") {
		t.Fatalf("print and soak: %v", p)
	}
	if p := pre(StrategyMinimum, Options{}, fixtureBriefs()); len(p) != 0 {
		t.Fatalf("nothing to pre-treat: %v", p)
	}
}

func TestDrying(t *testing.T) {
	dry := func(items ...Item) Drying {
		res := mustPlan(t, items, machine(), StrategyMinimum)
		return res.Loads[0].Drying
	}
	// Print forbids tumble even when the label allows it.
	printed := mk(1, "Футболка с принтом", care.ColorLight, lbl(40, care.ModeNormal, care.BleachAny, care.TumbleNormal, care.DryLine, 2), withPrint)
	if d := dry(printed); d.Tumble != care.TumbleNone || !strings.Contains(d.Steps[0], "принт") || d.Shade {
		t.Fatalf("print: %+v", d)
	}
	// Wool dries flat even if its label says line.
	wool := mk(1, "Свитер", care.ColorLight, lbl(30, care.ModeVeryMild, care.BleachNone, care.TumbleNone, care.DryLine, 1), fabric(care.FabricWool))
	if d := dry(wool); d.Natural != care.DryFlat || !slices.Contains(d.Steps, "Сушить горизонтально, расправив на полотенце") {
		t.Fatalf("wool: %+v", d)
	}
	// Dark goes out of direct sunlight.
	if d := dry(fixtureBriefs()); !d.Shade || !slices.Contains(d.Steps, "Не на прямом солнце — цвет выгорает") ||
		d.Tumble != care.TumbleLow || !strings.Contains(d.Steps[0], "низкой температуре") {
		t.Fatalf("dark: %+v", d)
	}
	towel := mk(1, "Полотенце", care.ColorWhite, towelLabel)
	if d := dry(towel); d.Tumble != care.TumbleNormal || d.Steps[0] != "Можно в сушильной машине" || d.Steps[1] != "Сушить на сушилке или верёвке" {
		t.Fatalf("towel: %+v", d)
	}
	shirt := mk(1, "Рубашка", care.ColorLight, lbl(40, care.ModeMild, care.BleachAny, care.TumbleNone, care.DryDrip, 3))
	if d := dry(shirt); d.Natural != care.DryDrip || d.Steps[0] != "Без сушильной машины" || !strings.Contains(d.Steps[1], "плечиках") {
		t.Fatalf("shirt: %+v", d)
	}
	// Strictest of items: one tumble-none item → no tumble for the load.
	if d := dry(mk(1, "a", care.ColorWhite, towelLabel), mk(2, "b", care.ColorWhite, lbl(60, care.ModeNormal, care.BleachAny, care.TumbleNone, care.DryLine, 3))); d.Tumble != care.TumbleNone {
		t.Fatalf("strictest tumble: %+v", d)
	}
}

func TestRationaleAndDetergent(t *testing.T) {
	items := append(toleranceFixture(), fixturePolo(), fixtureBriefs())
	items[3].ID, items[4].ID = 4, 5
	items = append(items,
		mk(6, "Спортивная майка", care.ColorColored, lbl(40, care.ModeMild, care.BleachNone, care.TumbleNone, care.DryLine, 0), category(care.CategorySport)),
		mk(7, "Белая простыня", care.ColorWhite, towelLabel),
		mk(8, "Светлая рубашка", care.ColorLight, lbl(40, care.ModeMild, care.BleachNonChlorine, care.TumbleLow, care.DryDrip, 3)),
		mk(9, "", care.ColorLight, lbl(40, care.ModeNormal, care.BleachNonChlorine, care.TumbleLow, care.DryDrip, 3)),
	)
	for _, s := range Strategies {
		res := mustPlan(t, items, machine(), s)
		for _, l := range res.Loads {
			if l.Rationale == "" || len(l.Detergent) == 0 {
				t.Fatalf("%s: empty rationale/detergent: %+v", s, l)
			}
			lim := items[slices.IndexFunc(items, func(it Item) bool { return it.ID == l.LimitingItemID })]
			if !strings.Contains(l.Rationale, lim.quotedName()) {
				t.Fatalf("%s: rationale %q must name limiting item %s", s, l.Rationale, lim.quotedName())
			}
			if !strings.Contains(l.Rationale, "Программа «") {
				t.Fatalf("%s: rationale %q must name the program", s, l.Rationale)
			}
		}
	}
	res := mustPlan(t, items, machine(), StrategyMinimum)
	// Temperature limited by one item, mode by another.
	dark, _ := loadOf(res, 1)
	split := mustPlan(t, []Item{
		mk(1, "Поло", care.ColorDark, poloLabel),
		mk(2, "Шёлковая блузка", care.ColorDark, lbl(40, care.ModeVeryMild, care.BleachNone, care.TumbleNone, care.DryFlat, 1)),
	}, machine(), StrategyMinimum).Loads[0]
	if !strings.HasPrefix(split.Rationale, "Ограничение задаёт «Поло»: 30°, очень деликатная") ||
		!strings.Contains(split.Rationale, "Режим «очень деликатная» требует «Шёлковая блузка»") {
		t.Fatalf("mode setter not named: %q", split.Rationale)
	}
	if !slices.Contains(dark.Detergent, "Средство для шерсти и шёлка (без энзимов)") || !slices.Contains(dark.Detergent, "Гель для тёмных вещей") {
		t.Fatalf("dark detergent: %v", dark.Detergent)
	}
	sport, _ := loadOf(res, 6)
	if !strings.HasPrefix(sport.Rationale, "Заход для «Спортивная майка»: 40°, деликатная, без барабана.") ||
		!slices.ContainsFunc(sport.Detergent, func(s string) bool { return strings.Contains(s, "кондиционера") }) ||
		!slices.Contains(sport.Detergent, "Средство для цветного белья") {
		t.Fatalf("sport: %q %v", sport.Rationale, sport.Detergent)
	}
	white, _ := loadOf(res, 7)
	if !slices.Contains(white.Detergent, "Средство для белого белья") || slices.Contains(white.Detergent, "Без отбеливателя и пятновыводителя с хлором") {
		t.Fatalf("white: %v", white.Detergent)
	}
	light, _ := loadOf(res, 9)
	if !strings.Contains(light.Rationale, "«Светлая рубашка»") || !slices.Contains(light.Detergent, "Универсальное средство без оптических отбеливателей") {
		t.Fatalf("light: %q %v", light.Rationale, light.Detergent)
	}
	unnamed := mk(42, "", care.ColorLight, towelLabel)
	if !strings.Contains(mustPlan(t, []Item{unnamed}, machine(), StrategyMinimum).Loads[0].Rationale, "«вещь #42»") {
		t.Fatal("unnamed item must be referenced by id")
	}
}

func TestEvaluate(t *testing.T) {
	m := machine()
	polo, briefs := fixturePolo(), fixtureBriefs()

	load, conflicts := Evaluate([]Item{briefs, polo}, m, StrategyBalanced, Options{})
	if len(conflicts) != 0 || load.TempC != 30 || !slices.Equal(load.ItemIDs, []int64{1, 2}) || load.Rationale == "" {
		t.Fatalf("compatible move: %+v %v", load, conflicts)
	}

	white := mk(3, "Белая футболка", care.ColorWhite, towelLabel)
	if _, c := Evaluate([]Item{polo, white}, m, StrategyMinimum, Options{}); !slices.ContainsFunc(c, func(s string) bool { return strings.Contains(s, "разные цвета") }) {
		t.Fatalf("color mix: %v", c)
	}
	towel := mk(4, "Тёмное полотенце", care.ColorDark, towelLabel)
	wool := mk(5, "Свитер", care.ColorDark, woolLabel, fabric(care.FabricWool))
	if _, c := Evaluate([]Item{towel, wool}, m, StrategyQuality, Options{}); !slices.ContainsFunc(c, func(s string) bool {
		return strings.Contains(s, "«Тёмное полотенце» будет постирана слишком бережно")
	}) {
		t.Fatalf("tolerance: %v", c)
	}
	if _, c := Evaluate([]Item{towel, wool}, m, StrategyMinimum, Options{}); len(c) != 0 {
		t.Fatalf("minimum has no tolerance limit: %v", c)
	}
	hand := mk(6, "Ручная", care.ColorDark, lbl(30, care.ModeHand, care.BleachNone, care.TumbleNone, care.DryFlat, 1), method(care.MethodHand))
	if l, c := Evaluate([]Item{polo, hand}, m, StrategyMinimum, Options{}); !l.HandWash ||
		!slices.Contains(c, "В заходе смешаны вещи для машины и для ручной стирки") {
		t.Fatalf("hand mix: %+v %v", l, c)
	}
	bleeder := mk(7, "Линяющая", care.ColorDark, poloLabel, withBleeds)
	if _, c := Evaluate([]Item{polo, bleeder}, m, StrategyBalanced, Options{}); !slices.Contains(c, "Линяющие вещи лежат вместе с нелиняющими") {
		t.Fatalf("bleeding mix: %v", c)
	}
	blazer := mk(8, "Пиджак", care.ColorDark, poloLabel, method(care.MethodSteamOnly))
	if l, c := Evaluate([]Item{polo, blazer}, m, StrategyBalanced, Options{}); len(c) != 1 || !strings.Contains(c[0], "«Пиджак» нельзя стирать") ||
		!slices.Equal(l.ItemIDs, []int64{1}) {
		t.Fatalf("not washable: %+v %v", l, c)
	}
	if l, c := Evaluate([]Item{blazer}, m, StrategyBalanced, Options{}); len(l.ItemIDs) != 0 || len(c) != 1 {
		t.Fatalf("only not washable: %+v %v", l, c)
	}
	heavy := []Item{mk(9, "a", care.ColorDark, poloLabel, weight(2000)), mk(10, "b", care.ColorDark, poloLabel, weight(2000))}
	if _, c := Evaluate(heavy, m, StrategyBalanced, Options{}); !slices.ContainsFunc(c, func(s string) bool { return strings.HasPrefix(s, "Перегруз") }) {
		t.Fatalf("overload: %v", c)
	}
}
