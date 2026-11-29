package care

import "testing"

func TestEverySpecCategoryHasDefaults(t *testing.T) {
	// Categories listed in docs/SPEC.md.
	spec := []Category{
		CategoryTShirt, CategoryPolo, CategoryShirt, CategoryTrousers, CategoryJeans, CategorySweater,
		CategoryBlazer, CategoryUnderwear, CategorySocks, CategorySport, CategoryBedding, CategoryTowel, CategoryShoes,
	}
	for _, c := range spec {
		d, ok := CategoryDefaults(c)
		if !ok {
			t.Fatalf("no defaults for %s", c)
		}
		if d.WeightG <= 0 || d.WearsBeforeWash <= 0 || d.NameRU == "" || !d.Method.Valid() {
			t.Errorf("incomplete defaults for %s: %+v", c, d)
		}
		if err := d.Label.Validate(); err != nil {
			t.Errorf("%s: %v", c, err)
		}
	}
	if len(Categories()) < len(spec) {
		t.Fatal("Categories() misses entries")
	}
}

func TestCategoryDefaultValues(t *testing.T) {
	cases := []struct {
		cat    Category
		weight int
		wears  int
		method Method
	}{
		{CategoryTShirt, 200, 1, MethodMachine},
		{CategoryJeans, 600, 5, MethodMachine},
		{CategoryBlazer, 900, 10, MethodSteamOnly},
		{CategoryUnderwear, 80, 1, MethodMachine},
		{CategoryTowel, 500, 3, MethodMachine},
	}
	for _, tc := range cases {
		d, _ := CategoryDefaults(tc.cat)
		if d.WeightG != tc.weight || d.WearsBeforeWash != tc.wears || d.Method != tc.method {
			t.Errorf("%s: got %d g / %d wears / %s", tc.cat, d.WeightG, d.WearsBeforeWash, d.Method)
		}
	}
	if blazer, _ := CategoryDefaults(CategoryBlazer); blazer.Label.Washable() {
		t.Error("blazer must not be washable by default")
	}
	if Category("spacesuit").Valid() {
		t.Error("unknown category must be invalid")
	}
}

func TestDefaultLabelMergesFabric(t *testing.T) {
	wool := DefaultLabel(CategorySweater, FabricWool)
	if wool.Wash.Mode != ModeVeryMild || wool.Dry.Natural != DryFlat || wool.Dry.Tumble != TumbleNone {
		t.Errorf("wool sweater: %+v", wool)
	}
	cottonTowel := DefaultLabel(CategoryTowel, FabricCotton)
	if cottonTowel.Wash.MaxTempC != 60 || cottonTowel.Wash.Mode != ModeNormal {
		t.Errorf("cotton towel: %+v", cottonTowel)
	}
	silkShirt := DefaultLabel(CategoryShirt, FabricSilk)
	if silkShirt.Wash.MaxTempC != 30 || silkShirt.Bleach != BleachNone {
		t.Errorf("silk shirt: %+v", silkShirt)
	}
	// Unknown category and fabric fall back to "other" without fabric limits.
	other, _ := CategoryDefaults(CategoryOther)
	if got := DefaultLabel("unknown", "unknown"); got != other.Label {
		t.Errorf("unknown: %+v", got)
	}
	for _, f := range Fabrics {
		if !f.Valid() {
			t.Errorf("fabric %s invalid", f)
		}
		if err := DefaultLabel(CategoryTShirt, f).Validate(); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
}

func TestEnumsValid(t *testing.T) {
	for _, m := range Methods {
		if !m.Valid() {
			t.Errorf("method %s", m)
		}
	}
	if !MethodHand.Washable() || MethodDryClean.Washable() || MethodSteamOnly.Washable() {
		t.Error("washable methods are machine and hand only")
	}
	for _, c := range ColorGroups {
		if !c.Valid() {
			t.Errorf("color %s", c)
		}
	}
	if ColorGroup("pink").Valid() || Fabric("kevlar").Valid() || Method("laser").Valid() {
		t.Error("unknown values must be invalid")
	}
}
