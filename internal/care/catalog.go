package care

import "slices"

// Method is how an item is cleaned.
type Method string

const (
	MethodMachine   Method = "machine"
	MethodHand      Method = "hand"
	MethodDryClean  Method = "dry_clean"
	MethodSteamOnly Method = "steam_only"
)

// Methods lists all care methods.
var Methods = []Method{MethodMachine, MethodHand, MethodDryClean, MethodSteamOnly}

// Valid reports whether m is known.
func (m Method) Valid() bool { return slices.Contains(Methods, m) }

// Washable reports whether items with this method can be washed in water.
func (m Method) Washable() bool { return m == MethodMachine || m == MethodHand }

// ColorGroup is a hard group: items of different groups never share a load.
type ColorGroup string

const (
	ColorWhite   ColorGroup = "white"
	ColorLight   ColorGroup = "light"
	ColorDark    ColorGroup = "dark"
	ColorColored ColorGroup = "colored"
)

// ColorGroups lists all color groups in display order.
var ColorGroups = []ColorGroup{ColorWhite, ColorLight, ColorDark, ColorColored}

// Valid reports whether c is known.
func (c ColorGroup) Valid() bool { return slices.Contains(ColorGroups, c) }

// Russian returns the group name in Russian.
func (c ColorGroup) Russian() string {
	switch c {
	case ColorWhite:
		return "белое"
	case ColorLight:
		return "светлое"
	case ColorDark:
		return "тёмное"
	case ColorColored:
		return "цветное"
	default:
		return string(c)
	}
}

// Fabric is the main material of an item.
type Fabric string

const (
	FabricCotton    Fabric = "cotton"
	FabricLinen     Fabric = "linen"
	FabricWool      Fabric = "wool"
	FabricSilk      Fabric = "silk"
	FabricViscose   Fabric = "viscose"
	FabricModal     Fabric = "modal"
	FabricTencel    Fabric = "tencel"
	FabricPolyester Fabric = "polyester"
	FabricAcrylic   Fabric = "acrylic"
	FabricBlend     Fabric = "blend"
)

// Fabrics lists all fabrics.
var Fabrics = []Fabric{
	FabricCotton, FabricLinen, FabricWool, FabricSilk, FabricViscose,
	FabricModal, FabricTencel, FabricPolyester, FabricAcrylic, FabricBlend,
}

// Valid reports whether f is known.
func (f Fabric) Valid() bool { return slices.Contains(Fabrics, f) }

// Category is the kind of garment.
type Category string

const (
	CategoryTShirt    Category = "tshirt"
	CategoryPolo      Category = "polo"
	CategoryShirt     Category = "shirt"
	CategoryTrousers  Category = "trousers"
	CategoryJeans     Category = "jeans"
	CategorySweater   Category = "sweater"
	CategoryBlazer    Category = "blazer"
	CategoryUnderwear Category = "underwear"
	CategorySocks     Category = "socks"
	CategorySport     Category = "sport"
	CategoryBedding   Category = "bedding"
	CategoryTowel     Category = "towel"
	CategoryShoes     Category = "shoes"
	CategoryOuterwear Category = "outerwear"
	CategoryDress     Category = "dress"
	CategoryOther     Category = "other"
)

// Defaults are the per-category starting values for a new item.
type Defaults struct {
	Category        Category `json:"category"`
	NameRU          string   `json:"name_ru"`
	WeightG         int      `json:"weight_g"`
	WearsBeforeWash int      `json:"wears_before_wash"`
	Method          Method   `json:"care_method"`
	Label           Label    `json:"care_label"`
}

func label(temp int, mode WashMode, bleach Bleach, tumble Tumble, natural NaturalDry, iron int) Label {
	return Label{
		Wash:         Wash{MaxTempC: temp, Mode: mode},
		Bleach:       bleach,
		Dry:          Dry{Tumble: tumble, Natural: natural},
		IronMax:      iron,
		Professional: Professional{DryCleanAllowed: true, WetCleanAllowed: true},
	}.Normalize()
}

// categoryDefaults is ordered for display; lookups go through CategoryDefaults.
var categoryDefaults = []Defaults{
	{CategoryTShirt, "Футболка", 200, 1, MethodMachine, label(40, ModeNormal, BleachNonChlorine, TumbleLow, DryLine, IronMedium)},
	{CategoryPolo, "Поло", 250, 1, MethodMachine, label(30, ModeMild, BleachNone, TumbleNone, DryLine, IronMedium)},
	{CategoryShirt, "Рубашка", 250, 1, MethodMachine, label(40, ModeMild, BleachNonChlorine, TumbleLow, DryDrip, IronHigh)},
	{CategoryTrousers, "Брюки", 500, 3, MethodMachine, label(30, ModeMild, BleachNone, TumbleNone, DryLine, IronMedium)},
	{CategoryJeans, "Джинсы", 600, 5, MethodMachine, label(30, ModeNormal, BleachNone, TumbleLow, DryLine, IronMedium)},
	{CategorySweater, "Свитер", 450, 4, MethodMachine, label(30, ModeVeryMild, BleachNone, TumbleNone, DryFlat, IronLow)},
	{CategoryBlazer, "Пиджак", 900, 10, MethodSteamOnly, label(TempNone, ModeDoNotWash, BleachNone, TumbleNone, DryLine, IronLow)},
	{CategoryUnderwear, "Бельё", 80, 1, MethodMachine, label(40, ModeNormal, BleachNonChlorine, TumbleLow, DryLine, IronNone)},
	{CategorySocks, "Носки", 60, 1, MethodMachine, label(40, ModeNormal, BleachNonChlorine, TumbleLow, DryLine, IronNone)},
	{CategorySport, "Спортивная одежда", 250, 1, MethodMachine, label(40, ModeMild, BleachNone, TumbleNone, DryLine, IronNone)},
	{CategoryBedding, "Постельное бельё", 1500, 7, MethodMachine, label(60, ModeNormal, BleachAny, TumbleNormal, DryLine, IronHigh)},
	{CategoryTowel, "Полотенце", 500, 3, MethodMachine, label(60, ModeNormal, BleachAny, TumbleNormal, DryLine, IronHigh)},
	{CategoryShoes, "Обувь", 700, 10, MethodHand, label(30, ModeHand, BleachNone, TumbleNone, DryLine, IronNone)},
	{CategoryOuterwear, "Верхняя одежда", 1200, 20, MethodMachine, label(30, ModeMild, BleachNone, TumbleLow, DryLine, IronLow)},
	{CategoryDress, "Платье", 350, 2, MethodMachine, label(30, ModeMild, BleachNone, TumbleNone, DryDrip, IronMedium)},
	{CategoryOther, "Другое", 300, 2, MethodMachine, label(40, ModeNormal, BleachNonChlorine, TumbleLow, DryLine, IronMedium)},
}

// Categories lists all category defaults in display order.
func Categories() []Defaults { return slices.Clone(categoryDefaults) }

// CategoryDefaults returns the defaults for c.
func CategoryDefaults(c Category) (Defaults, bool) {
	for _, d := range categoryDefaults {
		if d.Category == c {
			return d, true
		}
	}
	return Defaults{}, false
}

// Valid reports whether c is a known category.
func (c Category) Valid() bool {
	_, ok := CategoryDefaults(c)
	return ok
}

// fabricLimits are the typical label limits of a fabric. They are merged
// into the category defaults so that e.g. a wool polo gets 30° very mild.
var fabricLimits = map[Fabric]Label{
	FabricCotton:    label(60, ModeNormal, BleachAny, TumbleNormal, DryLine, IronHigh),
	FabricLinen:     label(60, ModeNormal, BleachNonChlorine, TumbleLow, DryLine, IronHigh),
	FabricWool:      label(30, ModeVeryMild, BleachNone, TumbleNone, DryFlat, IronLow),
	FabricSilk:      label(30, ModeVeryMild, BleachNone, TumbleNone, DryFlat, IronLow),
	FabricViscose:   label(30, ModeMild, BleachNone, TumbleNone, DryDrip, IronMedium),
	FabricModal:     label(30, ModeMild, BleachNonChlorine, TumbleLow, DryLine, IronMedium),
	FabricTencel:    label(30, ModeMild, BleachNonChlorine, TumbleLow, DryLine, IronMedium),
	FabricPolyester: label(40, ModeMild, BleachNonChlorine, TumbleLow, DryLine, IronLow),
	FabricAcrylic:   label(30, ModeMild, BleachNone, TumbleNone, DryFlat, IronLow),
	FabricBlend:     label(40, ModeNormal, BleachNonChlorine, TumbleLow, DryLine, IronMedium),
}

// DefaultLabel returns the suggested label for a category in a fabric:
// the strictest merge of the category default and the fabric limits.
func DefaultLabel(c Category, f Fabric) Label {
	d, ok := CategoryDefaults(c)
	if !ok {
		d, _ = CategoryDefaults(CategoryOther)
	}
	if lim, ok := fabricLimits[f]; ok {
		return Merge(d.Label, lim)
	}
	return d.Label
}
