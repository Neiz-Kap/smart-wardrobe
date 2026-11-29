package planner

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/Neiz-Kap/smart-laundry/internal/care"
)

func buildLoad(items []Item, m Machine, s Strategy, opts Options, k groupKey) Load {
	merged := care.MergeAll(labels(items)...)
	load := Load{
		ItemIDs:      make([]int64, 0, len(items)),
		Color:        k.color,
		Bleeds:       k.bleeds,
		HandWash:     k.hand,
		Label:        merged,
		TempC:        merged.Wash.MaxTempC,
		Mode:         merged.Wash.Mode,
		Detergent:    []string{},
		PreTreatment: []string{},
		HandSteps:    []string{},
		Warnings:     []string{},
	}
	for _, it := range items {
		load.ItemIDs = append(load.ItemIDs, it.ID)
		load.WeightG += it.weight()
	}
	slices.Sort(load.ItemIDs)
	load.CapacityG = capacityG(m, k.hand, merged.Wash.Mode, hasWool(items))
	if load.WeightG > load.CapacityG {
		load.Warnings = append(load.Warnings, fmt.Sprintf(
			"Вещи тяжелее допустимой загрузки (%d г из %d г) — стирайте их отдельно или частями", load.WeightG, load.CapacityG))
	}

	if !k.hand {
		if p, ok := selectProgram(m.Programs, merged, opts.HeavySoil); ok {
			load.Program = &p
			load.SpinRPM = min(merged.Wash.Mode.MaxSpin(), p.MaxSpin)
		} else {
			load.Warnings = append(load.Warnings, fmt.Sprintf(
				"У машины «%s» нет программы до %s в режиме «%s» или бережнее — рекомендуется ручная стирка",
				m.Name, care.TempLabel(merged.Wash.MaxTempC), merged.Wash.Mode.Russian()))
		}
	}

	if hasNonBleeding(items) {
		for _, it := range items {
			if it.Bleeds {
				load.Warnings = append(load.Warnings, fmt.Sprintf(
					"%s может линять и стирается с другими вещами — добавьте салфетку-ловушку цвета", it.quotedName()))
			}
		}
	}

	load.Detergent = detergent(items, merged, k.color)
	load.PreTreatment = preTreatment(items, merged, k.color, s, opts, load.Program)
	load.Drying = drying(items, merged, k.color)
	if load.HandWash || load.Program == nil {
		load.HandSteps = handSteps(items, merged, opts, load.Drying)
	}
	limiting := limitingItem(items)
	load.LimitingItemID = limiting.ID
	load.Rationale = rationale(items, merged, limiting, load)
	return load
}

func hasNonBleeding(items []Item) bool {
	return slices.ContainsFunc(items, func(it Item) bool { return !it.Bleeds })
}

// selectProgram picks the program that can wash at the load temperature with
// a mode at least as gentle as required. Among candidates it prefers the
// closest mode, regular programs over sport/quick ones, a prewash when the
// basket is heavily soiled, the lowest sufficient max temperature, then id.
func selectProgram(programs []Program, merged care.Label, heavySoil bool) (Program, bool) {
	need := merged.Wash.Mode.Strictness()
	var fits []Program
	for _, p := range programs {
		if merged.Wash.MaxTempC <= p.MaxTempC && p.Mode.WashMode().Strictness() >= need {
			fits = append(fits, p)
		}
	}
	if len(fits) == 0 {
		return Program{}, false
	}
	special := func(p Program) int { return boolInt(p.Mode == ProgramSport || p.Mode == ProgramQuick) }
	prewashPenalty := func(p Program) int { return boolInt(heavySoil && !p.HasPrewash) }
	slices.SortStableFunc(fits, func(a, b Program) int {
		return cmp.Or(
			cmp.Compare(a.Mode.WashMode().Strictness(), b.Mode.WashMode().Strictness()),
			cmp.Compare(special(a), special(b)),
			cmp.Compare(prewashPenalty(a), prewashPenalty(b)),
			cmp.Compare(a.MaxTempC, b.MaxTempC),
			cmp.Compare(a.ID, b.ID),
		)
	})
	return fits[0], true
}

// limitingItem returns the item with the strictest wash settings: the lowest
// temperature, then the most delicate mode, then the strictest tumble, then
// the lowest id.
func limitingItem(items []Item) Item {
	return slices.MinFunc(items, func(a, b Item) int {
		return cmp.Or(
			cmp.Compare(a.Label.Wash.MaxTempC, b.Label.Wash.MaxTempC),
			-cmp.Compare(a.Label.Wash.Mode.Strictness(), b.Label.Wash.Mode.Strictness()),
			-cmp.Compare(a.Label.Dry.Tumble.Strictness(), b.Label.Dry.Tumble.Strictness()),
			-cmp.Compare(boolInt(a.HasPrint), boolInt(b.HasPrint)),
			cmp.Compare(a.ID, b.ID),
		)
	})
}

func tumbleAllowed(items []Item, merged care.Label) care.Tumble {
	if slices.ContainsFunc(items, func(it Item) bool { return it.HasPrint }) {
		return care.TumbleNone
	}
	return merged.Dry.Tumble
}

func rationale(items []Item, merged care.Label, limiting Item, load Load) string {
	parts := []string{care.TempLabel(merged.Wash.MaxTempC), merged.Wash.Mode.Russian()}
	if tumbleAllowed(items, merged) == care.TumbleNone {
		parts = append(parts, "без барабана")
	}
	var b strings.Builder
	if len(items) == 1 {
		fmt.Fprintf(&b, "Заход для %s: %s.", limiting.quotedName(), strings.Join(parts, ", "))
	} else {
		fmt.Fprintf(&b, "Ограничение задаёт %s: %s.", limiting.quotedName(), strings.Join(parts, ", "))
		// Name a second item when temperature and mode are limited by different items.
		modeSetter := slices.MinFunc(items, func(a, b Item) int {
			return cmp.Or(
				-cmp.Compare(a.Label.Wash.Mode.Strictness(), b.Label.Wash.Mode.Strictness()),
				cmp.Compare(a.ID, b.ID),
			)
		})
		if modeSetter.Label.Wash.Mode.Strictness() > limiting.Label.Wash.Mode.Strictness() {
			fmt.Fprintf(&b, " Режим «%s» требует %s.", merged.Wash.Mode.Russian(), modeSetter.quotedName())
		}
		owners := map[int64]bool{}
		for _, it := range items {
			owners[it.OwnerID] = true
		}
		if len(owners) > 1 {
			b.WriteString(" Вещи разных владельцев стираются вместе — экономим воду.")
		}
	}
	if load.Program != nil {
		fmt.Fprintf(&b, " Программа «%s», отжим до %d об/мин.", load.Program.Name, load.SpinRPM)
	}
	return b.String()
}

func detergent(items []Item, merged care.Label, color care.ColorGroup) []string {
	var out []string
	switch color {
	case care.ColorWhite:
		out = append(out, "Средство для белого белья")
	case care.ColorLight:
		out = append(out, "Универсальное средство без оптических отбеливателей")
	case care.ColorDark:
		out = append(out, "Гель для тёмных вещей")
	case care.ColorColored:
		out = append(out, "Средство для цветного белья")
	}
	if slices.ContainsFunc(items, func(it Item) bool {
		return it.Fabric == care.FabricWool || it.Fabric == care.FabricSilk
	}) {
		out = append(out, "Средство для шерсти и шёлка (без энзимов)")
	}
	if merged.Bleach == care.BleachNone {
		out = append(out, "Без отбеливателя и пятновыводителя с хлором")
	}
	if slices.ContainsFunc(items, func(it Item) bool { return it.Category == care.CategorySport }) {
		out = append(out, "Без кондиционера для белья: он забивает мембраны спортивных тканей")
	}
	return out
}

func preTreatment(items []Item, merged care.Label, color care.ColorGroup, s Strategy, opts Options, p *Program) []string {
	out := []string{}
	var printed []string
	for _, it := range items {
		if it.HasPrint {
			printed = append(printed, it.quotedName())
		}
	}
	if len(printed) > 0 {
		out = append(out, "Выверните наизнанку: "+strings.Join(printed, ", "))
	}
	if color == care.ColorWhite && s == StrategyQuality && merged.Bleach != care.BleachNone {
		if merged.Bleach == care.BleachAny {
			out = append(out, "Можно добавить отбеливатель (допустим и хлорный)")
		} else {
			out = append(out, "Можно добавить кислородный отбеливатель (без хлора)")
		}
	}
	if opts.HeavySoil {
		out = append(out, fmt.Sprintf("Замочите на 30–60 минут в воде не горячее %s с пятновыводителем",
			care.TempLabel(min(merged.Wash.MaxTempC, 40))))
		if p != nil && p.HasPrewash {
			out = append(out, "Включите предстирку")
		}
	}
	if slices.ContainsFunc(items, func(it Item) bool { return it.Bleeds }) {
		out = append(out, "Положите салфетку-ловушку цвета")
	}
	return out
}

func drying(items []Item, merged care.Label, color care.ColorGroup) Drying {
	d := Drying{
		Tumble:  tumbleAllowed(items, merged),
		Natural: merged.Dry.Natural,
		Shade:   merged.Dry.Shade || color == care.ColorDark,
		Steps:   []string{},
	}
	if slices.ContainsFunc(items, func(it Item) bool { return it.Fabric == care.FabricWool }) {
		d.Natural = care.DryFlat
	}
	switch {
	case d.Tumble == care.TumbleNone && merged.Dry.Tumble != care.TumbleNone:
		d.Steps = append(d.Steps, "Без сушильной машины: принт может отклеиться")
	case d.Tumble == care.TumbleNone:
		d.Steps = append(d.Steps, "Без сушильной машины")
	case d.Tumble == care.TumbleLow:
		d.Steps = append(d.Steps, "Можно в сушильной машине на низкой температуре")
	default:
		d.Steps = append(d.Steps, "Можно в сушильной машине")
	}
	switch d.Natural {
	case care.DryFlat:
		d.Steps = append(d.Steps, "Сушить горизонтально, расправив на полотенце")
	case care.DryDrip:
		d.Steps = append(d.Steps, "Сушить на плечиках без отжима, дать стечь воде")
	default:
		d.Steps = append(d.Steps, "Сушить на сушилке или верёвке")
	}
	if d.Shade {
		d.Steps = append(d.Steps, "Не на прямом солнце — цвет выгорает")
	}
	return d
}

func handSteps(items []Item, merged care.Label, opts Options, d Drying) []string {
	temp := care.TempLabel(min(merged.Wash.MaxTempC, 40))
	gentle := merged.Wash.Mode.Strictness() >= care.ModeVeryMild.Strictness() ||
		slices.ContainsFunc(items, func(it Item) bool {
			return it.Fabric == care.FabricWool || it.Fabric == care.FabricSilk
		})
	soak := "Погрузите вещи и оставьте на 10–15 минут"
	if opts.HeavySoil {
		soak = "Погрузите вещи и оставьте на 30–60 минут"
	}
	wash := "Постирайте, уделяя внимание воротнику, манжетам и пятнам"
	if gentle {
		wash = "Аккуратно сжимайте и разжимайте вещи в воде — не трите и не выкручивайте"
	}
	steps := []string{
		fmt.Sprintf("Наберите воду не горячее %s", temp),
		"Полностью растворите средство в воде до того, как положить вещи",
		soak,
		wash,
		"Прополощите 2–3 раза в прохладной воде",
		"Отожмите без выкручивания: заверните вещь в сухое полотенце и прижмите",
	}
	return append(steps, d.Steps...)
}
