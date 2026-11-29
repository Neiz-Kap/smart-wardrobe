package store

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Neiz-Kap/smart-laundry/internal/care"
	"github.com/Neiz-Kap/smart-laundry/internal/planner"
	"github.com/Neiz-Kap/smart-laundry/internal/store/db"
)

func openTemp(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "nested", "sl.db")
	s, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s, path
}

type fixture struct {
	hh   db.Household
	user db.User
}

func seed(t *testing.T, s *Store) fixture {
	t.Helper()
	ctx := context.Background()
	hh, err := s.Q.CreateHousehold(ctx, "Дом")
	if err != nil {
		t.Fatal(err)
	}
	u, err := s.Q.CreateUser(ctx, db.CreateUserParams{HouseholdID: hh.ID, DisplayName: "Иван"})
	if err != nil {
		t.Fatal(err)
	}
	return fixture{hh: hh, user: u}
}

func itemParams(f fixture, name string, l care.Label) db.CreateItemParams {
	return db.CreateItemParams{
		HouseholdID: f.hh.ID, OwnerID: f.user.ID, Name: name, Category: string(care.CategoryPolo),
		Color: string(care.ColorDark), Fabric: string(care.FabricCotton), HasPrint: true,
		WearsBeforeWash: 1, State: StateDirty, CareMethod: string(care.MethodMachine), WeightG: 250,
		WashMaxTempC: int64(l.Wash.MaxTempC), WashMode: string(l.Wash.Mode), Bleach: string(l.Bleach),
		Tumble: string(l.Dry.Tumble), NaturalDry: string(l.Dry.Natural), DryShade: l.Dry.Shade,
		IronMax: int64(l.IronMax), DryCleanAllowed: l.Professional.DryCleanAllowed,
		WetCleanAllowed: l.Professional.WetCleanAllowed,
	}
}

func TestOpenAppliesPragmasAndMigrations(t *testing.T) {
	s, path := openTemp(t)
	ctx := context.Background()
	var fk int
	if err := s.DB.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&fk); err != nil || fk != 1 {
		t.Fatalf("foreign_keys = %d, %v", fk, err)
	}
	var mode string
	if err := s.DB.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&mode); err != nil || mode != "wal" {
		t.Fatalf("journal_mode = %q, %v", mode, err)
	}
	for _, table := range []string{"households", "users", "invites", "sessions", "items", "machines", "programs", "loads", "load_items"} {
		var n int
		if err := s.DB.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&n); err != nil || n != 1 {
			t.Fatalf("table %s missing", table)
		}
	}
	// Re-opening an existing database is a no-op migration.
	_ = s.Close()
	again, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	_ = again.Close()
}

func TestForeignKeysEnforced(t *testing.T) {
	s, _ := openTemp(t)
	_, err := s.Q.CreateUser(context.Background(), db.CreateUserParams{HouseholdID: 999, DisplayName: "x"})
	if err == nil {
		t.Fatal("expected foreign key violation")
	}
}

func TestItemCRUD(t *testing.T) {
	s, _ := openTemp(t)
	ctx := context.Background()
	f := seed(t, s)
	other := seed(t, s)
	label := care.DefaultLabel(care.CategoryPolo, care.FabricCotton)

	created, err := s.Q.CreateItem(ctx, itemParams(f, "Поло FILA", label))
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.GetItem(ctx, f.hh.ID, created.ID)
	if err != nil || got.Name != "Поло FILA" || !got.HasPrint || !reflect.DeepEqual(ItemLabel(got), label) {
		t.Fatalf("get = %+v, %v", got, err)
	}
	if _, err := s.GetItem(ctx, other.hh.ID, created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other household must not see the item: %v", err)
	}

	upd, err := s.Q.UpdateItem(ctx, db.UpdateItemParams{
		OwnerID: f.user.ID, Name: "Поло FILA чёрное", Category: got.Category, Color: got.Color, Fabric: got.Fabric,
		HasPrint: false, Bleeds: true, WearsBeforeWash: 2, CareMethod: got.CareMethod, WeightG: 300,
		WashMaxTempC: 30, WashMode: string(care.ModeMild), Bleach: got.Bleach, Tumble: got.Tumble, NaturalDry: got.NaturalDry,
		IronMax: 1, DryCleanAllowed: true, WetCleanAllowed: true, ID: got.ID, HouseholdID: f.hh.ID,
	})
	if err != nil || upd.Name != "Поло FILA чёрное" || upd.HasPrint || !upd.Bleeds || upd.WeightG != 300 {
		t.Fatalf("update = %+v, %v", upd, err)
	}

	worn, err := s.Q.SetItemWear(ctx, db.SetItemWearParams{WearCount: 2, State: StateDirty, ID: got.ID, HouseholdID: f.hh.ID})
	if err != nil || worn.WearCount != 2 || worn.State != StateDirty {
		t.Fatalf("wear = %+v, %v", worn, err)
	}

	state := StateDirty
	list, err := s.Q.ListItems(ctx, db.ListItemsParams{HouseholdID: f.hh.ID, State: &state})
	if err != nil || len(list) != 1 {
		t.Fatalf("list dirty = %v, %v", list, err)
	}
	clean := StateClean
	if list, _ := s.Q.ListItems(ctx, db.ListItemsParams{HouseholdID: f.hh.ID, State: &clean}); len(list) != 0 {
		t.Fatalf("list clean = %v", list)
	}
	if list, _ := s.Q.ListItems(ctx, db.ListItemsParams{HouseholdID: f.hh.ID, OwnerID: &other.user.ID}); len(list) != 0 {
		t.Fatalf("owner filter = %v", list)
	}

	if err := s.DeleteItem(ctx, other.hh.ID, got.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete from other household: %v", err)
	}
	if err := s.DeleteItem(ctx, f.hh.ID, got.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetItem(ctx, f.hh.ID, got.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted item still there: %v", err)
	}
}

func TestMachineCRUDWithPrograms(t *testing.T) {
	s, _ := openTemp(t)
	ctx := context.Background()
	f := seed(t, s)

	hand, err := CreateHandWashMachine(ctx, s.Q, f.hh.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CreateHandWashMachine(ctx, s.Q, f.hh.ID); err == nil {
		t.Fatal("only one hand-wash machine per household")
	}

	programs := []ProgramInput{
		{Name: "Хлопок", MaxTempC: 90, MaxSpin: 1400, Mode: planner.ProgramNormal, HasPrewash: true},
		{Name: "Шерсть", MaxTempC: 40, MaxSpin: 800, Mode: planner.ProgramWool},
	}
	m, err := s.CreateMachine(ctx, f.hh.ID, "Bosch", 7, programs)
	if err != nil || len(m.Programs) != 2 || m.Programs[0].Name != "Хлопок" || !m.Programs[0].HasPrewash {
		t.Fatalf("create = %+v, %v", m, err)
	}

	got, err := s.GetMachine(ctx, f.hh.ID, m.ID)
	if err != nil || got.CapacityKg != 7 || len(got.Programs) != 2 || got.Programs[1].Mode != "wool" {
		t.Fatalf("get = %+v, %v", got, err)
	}
	pm := PlannerMachine(got)
	if pm.CapacityKg != 7 || pm.HandWash || len(pm.Programs) != 2 || pm.Programs[1].Mode != planner.ProgramWool {
		t.Fatalf("planner machine = %+v", pm)
	}

	upd, err := s.UpdateMachine(ctx, f.hh.ID, m.ID, "Bosch Serie 6", 8, programs[:1])
	if err != nil || upd.Name != "Bosch Serie 6" || upd.CapacityKg != 8 || len(upd.Programs) != 1 {
		t.Fatalf("update = %+v, %v", upd, err)
	}
	if h, err := s.UpdateMachine(ctx, f.hh.ID, hand.ID, "Таз", 3, programs); err != nil || len(h.Programs) != 0 {
		t.Fatalf("hand-wash machine keeps no programs: %+v, %v", h, err)
	}
	if _, err := s.UpdateMachine(ctx, f.hh.ID+100, m.ID, "x", 1, nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("update foreign machine: %v", err)
	}

	list, err := s.ListMachines(ctx, f.hh.ID)
	if err != nil || len(list) != 2 || list[0].ID != m.ID || !list[1].IsHandWash || list[1].Programs == nil {
		t.Fatalf("list = %+v, %v", list, err)
	}

	if err := s.DeleteMachine(ctx, f.hh.ID, hand.ID); !errors.Is(err, ErrProtected) {
		t.Fatalf("hand-wash delete: %v", err)
	}
	if err := s.DeleteMachine(ctx, f.hh.ID, m.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetMachine(ctx, f.hh.ID, m.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted machine: %v", err)
	}
	var n int
	if err := s.DB.QueryRowContext(ctx, "SELECT count(*) FROM programs WHERE machine_id = ?", m.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("programs must cascade: %d", n)
	}
	if err := s.DeleteMachine(ctx, f.hh.ID, 12345); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete missing: %v", err)
	}
}

func TestLoadsWithItemsSurviveReopen(t *testing.T) {
	s, path := openTemp(t)
	ctx := context.Background()
	f := seed(t, s)
	m, err := s.CreateMachine(ctx, f.hh.ID, "Bosch", 6, []ProgramInput{
		{Name: "Деликатная", MaxTempC: 40, MaxSpin: 800, Mode: planner.ProgramMild},
	})
	if err != nil {
		t.Fatal(err)
	}
	polo, _ := s.Q.CreateItem(ctx, itemParams(f, "Поло", care.DefaultLabel(care.CategoryPolo, care.FabricCotton)))
	briefs, _ := s.Q.CreateItem(ctx, itemParams(f, "Бельё", care.DefaultLabel(care.CategoryUnderwear, care.FabricCotton)))

	owners := map[int64]string{f.user.ID: f.user.DisplayName}
	res, err := planner.Plan(PlannerItems([]db.Item{polo, briefs}, owners), PlannerMachine(m), planner.StrategyBalanced)
	if err != nil || len(res.Loads) != 1 {
		t.Fatalf("plan = %+v, %v", res, err)
	}
	created, err := s.CreateLoads(ctx, f.hh.ID, []NewLoad{{
		MachineID: &m.ID, MachineName: m.Name, Strategy: planner.StrategyBalanced, Plan: res.Loads[0],
	}})
	if err != nil || len(created) != 1 {
		t.Fatalf("create loads = %v, %v", created, err)
	}
	l := created[0]
	if l.Status != StatusCreated || len(l.Items) != 2 || l.ProgramName != "Деликатная" || l.TempC != 30 ||
		l.Position != 1 || !reflect.DeepEqual(l.Plan, res.Loads[0]) {
		t.Fatalf("load = %+v", l)
	}
	for _, it := range l.Items {
		if it.State != StateInLoad || it.LoadID == nil || *it.LoadID != l.ID {
			t.Fatalf("item not in load: %+v", it)
		}
	}

	_ = s.Close()
	s2, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()

	got, err := s2.GetLoad(ctx, f.hh.ID, l.ID)
	if err != nil || len(got.Items) != 2 || !reflect.DeepEqual(got.Plan, l.Plan) || got.Rationale != l.Rationale {
		t.Fatalf("after reopen: %+v, %v", got, err)
	}
	active, err := s2.ListLoads(ctx, f.hh.ID, false)
	if err != nil || len(active) != 1 || len(active[0].Items) != 2 {
		t.Fatalf("active = %+v, %v", active, err)
	}
	archived, err := s2.ListLoads(ctx, f.hh.ID, true)
	if err != nil || len(archived) != 0 {
		t.Fatalf("archived = %+v, %v", archived, err)
	}
	if _, err := s2.GetLoad(ctx, f.hh.ID+1, l.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign load: %v", err)
	}

	if err := s2.DeleteLoad(ctx, f.hh.ID, l.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s2.GetLoad(ctx, f.hh.ID, l.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted load: %v", err)
	}
	for _, id := range []int64{polo.ID, briefs.ID} {
		it, _ := s2.GetItem(ctx, f.hh.ID, id)
		if it.State != StateClean || it.WearCount != 0 || it.LoadID != nil {
			t.Fatalf("item after delete: %+v", it)
		}
	}
	if err := s2.DeleteLoad(ctx, f.hh.ID, l.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("double delete: %v", err)
	}
}

func TestSessionSecretPersisted(t *testing.T) {
	s, _ := openTemp(t)
	ctx := context.Background()
	first, err := s.SessionSecret(ctx, "")
	if err != nil || len(first) < 32 {
		t.Fatalf("generated secret = %q, %v", first, err)
	}
	second, _ := s.SessionSecret(ctx, "")
	if string(first) != string(second) {
		t.Fatal("generated secret must be stable")
	}
	if got, _ := s.SessionSecret(ctx, "from-env"); string(got) != "from-env" {
		t.Fatalf("configured secret ignored: %q", got)
	}
	if HashToken([]byte("a"), "t") == HashToken([]byte("b"), "t") {
		t.Fatal("hash must depend on secret")
	}
}

func TestCreateHouseholdAddsHandWashMachine(t *testing.T) {
	s, _ := openTemp(t)
	ctx := context.Background()
	acc, err := s.CreateHousehold(ctx, "Дом", "Иван")
	if err != nil {
		t.Fatal(err)
	}
	ms, err := s.ListMachines(ctx, acc.Household.ID)
	if err != nil || len(ms) != 1 || !ms[0].IsHandWash || ms[0].Name != HandWashMachineName {
		t.Fatalf("machines = %+v, %v", ms, err)
	}
}

func TestCreateLoadsClaimsOnlyDirtyItems(t *testing.T) {
	s, _ := openTemp(t)
	ctx := context.Background()
	f := seed(t, s)
	m, err := s.CreateMachine(ctx, f.hh.ID, "Bosch", 6, []ProgramInput{{Name: "Хлопок", MaxTempC: 90, MaxSpin: 1400, Mode: planner.ProgramNormal}})
	if err != nil {
		t.Fatal(err)
	}
	it, _ := s.Q.CreateItem(ctx, itemParams(f, "Поло", care.DefaultLabel(care.CategoryPolo, care.FabricCotton)))
	res, err := planner.Plan(PlannerItems([]db.Item{it}, nil), PlannerMachine(m), planner.StrategyBalanced)
	if err != nil {
		t.Fatal(err)
	}
	nl := NewLoad{MachineID: &m.ID, MachineName: m.Name, Strategy: planner.StrategyBalanced, Plan: res.Loads[0]}
	if _, err := s.CreateLoads(ctx, f.hh.ID, []NewLoad{nl}); err != nil {
		t.Fatal(err)
	}
	// A second, concurrent plan of the same basket must not claim the item again.
	if _, err := s.CreateLoads(ctx, f.hh.ID, []NewLoad{nl}); !errors.Is(err, ErrItemNotDirty) {
		t.Fatalf("second claim: %v", err)
	}
	loads, _ := s.ListLoads(ctx, f.hh.ID, false)
	if len(loads) != 1 {
		t.Fatalf("failed plan must roll back, got %d loads", len(loads))
	}
	// Items of another household cannot be claimed either.
	other := seed(t, s)
	if _, err := s.CreateLoads(ctx, other.hh.ID, []NewLoad{nl}); !errors.Is(err, ErrItemNotDirty) {
		t.Fatalf("foreign claim: %v", err)
	}
}
