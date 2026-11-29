package care

import (
	"reflect"
	"testing"
)

// sampleLabels covers every value of every field at least once.
func sampleLabels() []Label {
	return []Label{
		Lenient(),
		label(60, ModeNormal, BleachAny, TumbleNormal, DryLine, IronHigh),
		label(40, ModeMild, BleachNonChlorine, TumbleLow, DryDrip, IronMedium),
		label(30, ModeVeryMild, BleachNone, TumbleNone, DryFlat, IronLow),
		label(TempCold, ModeHand, BleachNone, TumbleNone, DryFlat, IronNone),
		label(TempNone, ModeDoNotWash, BleachNone, TumbleNone, DryLine, IronNone),
		{
			Wash:    Wash{MaxTempC: 40, Mode: ModeNormal},
			Bleach:  BleachAny,
			Dry:     Dry{Tumble: TumbleLow, Natural: DryLine, Shade: true},
			IronMax: IronMedium,
			Professional: Professional{
				DryCleanAllowed: false,
				WetCleanAllowed: true,
			},
		},
	}
}

func TestTempStep(t *testing.T) {
	cases := []struct {
		temp int
		want int
	}{
		{95, 0}, {90, 1}, {60, 1}, {50, 2}, {40, 2}, {30, 3}, {TempCold, 4}, {15, 4}, {TempNone, 5}, {-1, 5},
	}
	for _, tc := range cases {
		if got := TempStep(tc.temp); got != tc.want {
			t.Errorf("TempStep(%d) = %d, want %d", tc.temp, got, tc.want)
		}
	}
}

func TestModeStrictnessOrder(t *testing.T) {
	order := []WashMode{ModeNormal, ModeMild, ModeVeryMild, ModeHand, ModeDoNotWash}
	for i := 1; i < len(order); i++ {
		if order[i-1].Strictness() >= order[i].Strictness() {
			t.Errorf("%s must be less strict than %s", order[i-1], order[i])
		}
	}
	if WashMode("bogus").Valid() {
		t.Error("unknown mode must be invalid")
	}
}

func TestMergeCommutative(t *testing.T) {
	ls := sampleLabels()
	for i, a := range ls {
		for j, b := range ls {
			if ab, ba := Merge(a, b), Merge(b, a); !reflect.DeepEqual(ab, ba) {
				t.Errorf("Merge(%d,%d) = %+v, Merge(%d,%d) = %+v", i, j, ab, j, i, ba)
			}
		}
	}
}

func TestMergeIdempotent(t *testing.T) {
	for i, a := range sampleLabels() {
		n := a.Normalize()
		if got := Merge(a, a); !reflect.DeepEqual(got, n) {
			t.Errorf("Merge(l%d, l%d) = %+v, want %+v", i, i, got, n)
		}
	}
}

func TestMergeAssociative(t *testing.T) {
	ls := sampleLabels()
	for _, a := range ls {
		for _, b := range ls {
			for _, c := range ls {
				if l, r := Merge(Merge(a, b), c), Merge(a, Merge(b, c)); !reflect.DeepEqual(l, r) {
					t.Fatalf("not associative: %+v vs %+v", l, r)
				}
			}
		}
	}
}

func TestMergeLenientIsIdentity(t *testing.T) {
	for _, a := range sampleLabels() {
		if got := Merge(Lenient(), a); !reflect.DeepEqual(got, a.Normalize()) {
			t.Errorf("Merge(Lenient, %+v) = %+v", a, got)
		}
	}
	if got := MergeAll(); !reflect.DeepEqual(got, Lenient()) {
		t.Errorf("MergeAll() = %+v", got)
	}
}

func TestMergeStrictestWinsPerField(t *testing.T) {
	base := Lenient()
	cases := []struct {
		name   string
		strict func(Label) Label
		check  func(Label) bool
	}{
		{"temperature", func(l Label) Label { l.Wash.MaxTempC = 30; return l }, func(m Label) bool { return m.Wash.MaxTempC == 30 }},
		{"mode mild", func(l Label) Label { l.Wash.Mode = ModeMild; return l }, func(m Label) bool { return m.Wash.Mode == ModeMild }},
		{"mode very mild", func(l Label) Label { l.Wash.Mode = ModeVeryMild; return l }, func(m Label) bool { return m.Wash.Mode == ModeVeryMild }},
		{"mode hand", func(l Label) Label { l.Wash.Mode = ModeHand; return l }, func(m Label) bool { return m.Wash.Mode == ModeHand }},
		{"do not wash mode zeroes temp", func(l Label) Label { l.Wash.Mode = ModeDoNotWash; return l }, func(m Label) bool {
			return m.Wash.Mode == ModeDoNotWash && m.Wash.MaxTempC == TempNone && !m.Washable()
		}},
		{"zero temp means do not wash", func(l Label) Label { l.Wash.MaxTempC = TempNone; return l }, func(m Label) bool {
			return m.Wash.Mode == ModeDoNotWash
		}},
		{"bleach non chlorine", func(l Label) Label { l.Bleach = BleachNonChlorine; return l }, func(m Label) bool { return m.Bleach == BleachNonChlorine }},
		{"bleach none", func(l Label) Label { l.Bleach = BleachNone; return l }, func(m Label) bool { return m.Bleach == BleachNone }},
		{"tumble low", func(l Label) Label { l.Dry.Tumble = TumbleLow; return l }, func(m Label) bool { return m.Dry.Tumble == TumbleLow }},
		{"tumble none", func(l Label) Label { l.Dry.Tumble = TumbleNone; return l }, func(m Label) bool { return m.Dry.Tumble == TumbleNone }},
		{"natural drip", func(l Label) Label { l.Dry.Natural = DryDrip; return l }, func(m Label) bool { return m.Dry.Natural == DryDrip }},
		{"natural flat", func(l Label) Label { l.Dry.Natural = DryFlat; return l }, func(m Label) bool { return m.Dry.Natural == DryFlat }},
		{"shade", func(l Label) Label { l.Dry.Shade = true; return l }, func(m Label) bool { return m.Dry.Shade }},
		{"iron", func(l Label) Label { l.IronMax = IronLow; return l }, func(m Label) bool { return m.IronMax == IronLow }},
		{"no iron", func(l Label) Label { l.IronMax = IronNone; return l }, func(m Label) bool { return m.IronMax == IronNone }},
		{"dry clean forbidden", func(l Label) Label { l.Professional.DryCleanAllowed = false; return l }, func(m Label) bool { return !m.Professional.DryCleanAllowed }},
		{"wet clean forbidden", func(l Label) Label { l.Professional.WetCleanAllowed = false; return l }, func(m Label) bool { return !m.Professional.WetCleanAllowed }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			strict := tc.strict(base)
			for _, m := range []Label{Merge(base, strict), Merge(strict, base)} {
				if !tc.check(m) {
					t.Fatalf("strictest value lost: %+v", m)
				}
			}
		})
	}
}

func TestMergeMixedFields(t *testing.T) {
	// Each label is strict in a different field; the merge takes the strictest of each.
	polo := label(30, ModeMild, BleachNone, TumbleNone, DryLine, IronMedium)
	briefs := label(40, ModeNormal, BleachNonChlorine, TumbleLow, DryLine, IronNone)
	got := Merge(polo, briefs)
	want := label(30, ModeMild, BleachNone, TumbleNone, DryLine, IronNone)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestValidate(t *testing.T) {
	for i, l := range sampleLabels() {
		if err := l.Validate(); err != nil {
			t.Errorf("label %d: unexpected error %v", i, err)
		}
	}
	bad := []func(*Label){
		func(l *Label) { l.Wash.MaxTempC = 100 },
		func(l *Label) { l.Wash.MaxTempC = -5 },
		func(l *Label) { l.Wash.Mode = "spin" },
		func(l *Label) { l.Bleach = "maybe" },
		func(l *Label) { l.Dry.Tumble = "hot" },
		func(l *Label) { l.Dry.Natural = "air" },
		func(l *Label) { l.IronMax = 4 },
		func(l *Label) { l.IronMax = -1 },
	}
	for i, mutate := range bad {
		l := Lenient()
		mutate(&l)
		if l.Validate() == nil {
			t.Errorf("case %d: expected validation error for %+v", i, l)
		}
	}
}

func TestLabels(t *testing.T) {
	if TempLabel(30) != "30°" || TempLabel(TempCold) != "холодная" || TempLabel(TempNone) != "не стирать" {
		t.Error("unexpected temperature labels")
	}
	for _, m := range WashModes {
		if m.Russian() == string(m) {
			t.Errorf("mode %s has no Russian name", m)
		}
	}
	for _, c := range ColorGroups {
		if c.Russian() == string(c) {
			t.Errorf("color %s has no Russian name", c)
		}
	}
	if ModeNormal.MaxSpin() <= ModeMild.MaxSpin() || ModeMild.MaxSpin() <= ModeVeryMild.MaxSpin() ||
		ModeVeryMild.MaxSpin() <= ModeHand.MaxSpin() || ModeDoNotWash.MaxSpin() != 0 {
		t.Error("spin must decrease with mode strictness")
	}
}
