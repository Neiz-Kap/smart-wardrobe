package planner

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/Neiz-Kap/smart-laundry/internal/care"
)

// DefaultBasinG is the capacity of a hand-wash basin when the hand-wash
// machine has no capacity configured.
const DefaultBasinG = 2000

// Plan splits items into loads for machine m using strategy s.
func Plan(items []Item, m Machine, s Strategy) (Result, error) {
	return PlanWith(items, m, s, Options{})
}

// PlanWith is Plan with basket-level options.
func PlanWith(items []Item, m Machine, s Strategy, opts Options) (Result, error) {
	if err := validate(items, m, s); err != nil {
		return Result{}, err
	}
	sorted := slices.Clone(items)
	slices.SortFunc(sorted, func(a, b Item) int { return cmp.Compare(a.ID, b.ID) })

	res := Result{Loads: []Load{}, NotWashable: []NotWashable{}}
	groups := map[groupKey][]Item{}
	for _, it := range sorted {
		if nw, ok := notWashable(it); ok {
			res.NotWashable = append(res.NotWashable, nw)
			continue
		}
		k := keyOf(it, m, s)
		groups[k] = append(groups[k], it)
	}

	keys := make([]groupKey, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, compareKeys)

	for _, k := range keys {
		for _, cluster := range clusterByTolerance(groups[k], s.Tolerance()) {
			capG := capacityG(m, k.hand, care.MergeAll(labels(cluster)...).Wash.Mode, hasWool(cluster))
			for _, bin := range packFFD(cluster, capG) {
				load := buildLoad(bin, m, s, opts, k)
				res.Loads = append(res.Loads, load)
			}
		}
	}
	return res, nil
}

// Evaluate recomputes a load whose items were chosen by the user (for example
// after a drag-and-drop move) and reports which hard rules it breaks.
func Evaluate(items []Item, m Machine, s Strategy, opts Options) (Load, []string) {
	sorted := slices.Clone(items)
	slices.SortFunc(sorted, func(a, b Item) int { return cmp.Compare(a.ID, b.ID) })

	var conflicts []string
	var washable []Item
	for _, it := range sorted {
		if _, ok := notWashable(it); ok {
			conflicts = append(conflicts, fmt.Sprintf("%s нельзя стирать в воде", it.quotedName()))
			continue
		}
		washable = append(washable, it)
	}
	if len(washable) == 0 {
		return Load{ItemIDs: []int64{}, Detergent: []string{}, PreTreatment: []string{}, Warnings: []string{},
			HandSteps: []string{}, Drying: Drying{Steps: []string{}}}, conflicts
	}

	keys := map[groupKey]bool{}
	for _, it := range washable {
		keys[keyOf(it, m, s)] = true
	}
	ks := make([]groupKey, 0, len(keys))
	for k := range keys {
		ks = append(ks, k)
	}
	slices.SortFunc(ks, compareKeys)
	k := ks[0]
	if len(ks) > 1 {
		hand, colors, bleedMix := false, map[care.ColorGroup]bool{}, false
		for _, other := range ks {
			hand = hand || other.hand != k.hand
			colors[other.color] = true
			bleedMix = bleedMix || other.bleeds != k.bleeds
		}
		if hand {
			conflicts = append(conflicts, "В заходе смешаны вещи для машины и для ручной стирки")
			k.hand = true
		}
		if len(colors) > 1 {
			conflicts = append(conflicts, "В заходе смешаны разные цвета — вещи могут окраситься")
		}
		if bleedMix {
			conflicts = append(conflicts, "Линяющие вещи лежат вместе с нелиняющими")
		}
	}

	load := buildLoad(washable, m, s, opts, k)
	tol := s.Tolerance()
	for _, it := range washable {
		if dt, dm := downgrade(it, load.Label); tol >= 0 && (dt > tol || dm > tol) {
			conflicts = append(conflicts, fmt.Sprintf(
				"%s будет постирана слишком бережно для стратегии: на %d ступ. холоднее и на %d ступ. деликатнее",
				it.quotedName(), dt, dm))
		}
	}
	if load.WeightG > load.CapacityG {
		conflicts = append(conflicts, fmt.Sprintf("Перегруз: %d г при допустимых %d г", load.WeightG, load.CapacityG))
	}
	return load, conflicts
}

func validate(items []Item, m Machine, s Strategy) error {
	if !s.Valid() {
		return fmt.Errorf("неизвестная стратегия %q", s)
	}
	if !m.HandWash && m.CapacityKg <= 0 {
		return errors.New("у машины должна быть положительная вместимость")
	}
	seen := map[int64]bool{}
	for _, it := range items {
		if seen[it.ID] {
			return fmt.Errorf("вещь #%d передана дважды", it.ID)
		}
		seen[it.ID] = true
		if !it.Color.Valid() {
			return fmt.Errorf("%s: неизвестная цвет-группа %q", it.quotedName(), it.Color)
		}
		if !it.Method.Valid() {
			return fmt.Errorf("%s: неизвестный способ ухода %q", it.quotedName(), it.Method)
		}
		if err := it.Label.Validate(); err != nil {
			return fmt.Errorf("%s: %w", it.quotedName(), err)
		}
	}
	for _, p := range m.Programs {
		if !p.Mode.Valid() {
			return fmt.Errorf("программа «%s»: неизвестный режим %q", p.Name, p.Mode)
		}
	}
	return nil
}

func notWashable(it Item) (NotWashable, bool) {
	var rec string
	switch {
	case it.Method == care.MethodDryClean:
		rec = "Только химчистка — отнесите в химчистку, не стирайте дома."
	case it.Method == care.MethodSteamOnly:
		rec = "Не стирать: освежите отпаривателем и проветрите на плечиках."
	case !it.Label.Washable():
		if it.Label.Professional.DryCleanAllowed {
			rec = "Стирка запрещена биркой — отнесите в химчистку."
		} else {
			rec = "Стирка запрещена биркой — освежите отпаривателем или проветриванием."
		}
	default:
		return NotWashable{}, false
	}
	return NotWashable{ItemID: it.ID, Name: it.Name, Recommendation: rec}, true
}

// groupKey identifies a hard group: items of different groups never mix.
type groupKey struct {
	hand   bool
	color  care.ColorGroup
	bleeds bool
}

func keyOf(it Item, m Machine, s Strategy) groupKey {
	k := groupKey{hand: m.HandWash || it.Method == care.MethodHand, color: it.Color, bleeds: it.Bleeds}
	if it.Bleeds && s == StrategyMinimum {
		k.color, k.bleeds = care.ColorDark, false
	}
	return k
}

func compareKeys(a, b groupKey) int {
	return cmp.Or(
		cmp.Compare(boolInt(a.hand), boolInt(b.hand)),
		cmp.Compare(slices.Index(care.ColorGroups, a.color), slices.Index(care.ColorGroups, b.color)),
		cmp.Compare(boolInt(a.bleeds), boolInt(b.bleeds)),
	)
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func labels(items []Item) []care.Label {
	out := make([]care.Label, len(items))
	for i, it := range items {
		out[i] = it.Label
	}
	return out
}

// downgrade returns by how many steps load settings are colder (dt) and more
// delicate (dm) than item allows.
func downgrade(it Item, load care.Label) (dt, dm int) {
	dt = care.TempStep(load.Wash.MaxTempC) - care.TempStep(it.Label.Wash.MaxTempC)
	dm = load.Wash.Mode.Strictness() - it.Label.Wash.Mode.Strictness()
	return max(dt, 0), max(dm, 0)
}

func withinTolerance(items []Item, merged care.Label, tol int) bool {
	if tol < 0 {
		return true
	}
	for _, it := range items {
		if dt, dm := downgrade(it, merged); dt > tol || dm > tol {
			return false
		}
	}
	return true
}

// clusterByTolerance greedily groups items so that no item is downgraded more
// than tol steps. Items are visited strictest first, so each cluster is
// anchored by its most delicate item.
func clusterByTolerance(items []Item, tol int) [][]Item {
	order := slices.Clone(items)
	slices.SortStableFunc(order, func(a, b Item) int {
		return cmp.Or(
			-cmp.Compare(care.TempStep(a.Label.Wash.MaxTempC), care.TempStep(b.Label.Wash.MaxTempC)),
			-cmp.Compare(a.Label.Wash.Mode.Strictness(), b.Label.Wash.Mode.Strictness()),
			cmp.Compare(a.ID, b.ID),
		)
	})
	var clusters [][]Item
	var merged []care.Label
	for _, it := range order {
		placed := false
		for i := range clusters {
			m := care.Merge(merged[i], it.Label)
			candidate := append(slices.Clone(clusters[i]), it)
			if withinTolerance(candidate, m, tol) {
				clusters[i], merged[i] = candidate, m
				placed = true
				break
			}
		}
		if !placed {
			clusters = append(clusters, []Item{it})
			merged = append(merged, it.Label)
		}
	}
	return clusters
}

func hasWool(items []Item) bool {
	return slices.ContainsFunc(items, func(it Item) bool { return it.Fabric == care.FabricWool })
}

// capacityG returns the maximum load weight in grams. Delicate (mild and
// stricter) and wool loads are filled to 50% only.
func capacityG(m Machine, hand bool, mode care.WashMode, wool bool) int {
	if hand {
		if m.HandWash && m.CapacityKg > 0 {
			return int(m.CapacityKg * 1000)
		}
		return DefaultBasinG
	}
	capG := int(m.CapacityKg * 1000)
	if wool || mode.Strictness() >= care.ModeMild.Strictness() {
		capG /= 2
	}
	return capG
}

// packFFD bin-packs items by weight (first-fit decreasing). An item heavier
// than the capacity gets a bin of its own.
func packFFD(items []Item, capG int) [][]Item {
	order := slices.Clone(items)
	slices.SortStableFunc(order, func(a, b Item) int {
		return cmp.Or(-cmp.Compare(a.weight(), b.weight()), cmp.Compare(a.ID, b.ID))
	})
	var bins [][]Item
	var used []int
	for _, it := range order {
		w := it.weight()
		placed := false
		for i := range bins {
			if used[i]+w <= capG {
				bins[i] = append(bins[i], it)
				used[i] += w
				placed = true
				break
			}
		}
		if !placed {
			bins = append(bins, []Item{it})
			used = append(used, w)
		}
	}
	return bins
}
