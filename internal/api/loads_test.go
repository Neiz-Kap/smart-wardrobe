package api

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
)

type household struct {
	ivan, liya *client
	ivanMe     meDTO
	liyaMe     meDTO
	machine    machineDTO
	hand       machineDTO
}

func setupHousehold(t *testing.T, env *testEnv) household {
	t.Helper()
	var h household
	h.ivan, h.ivanMe = env.signup("Иван")
	var inv inviteDTO
	h.ivan.expect(http.StatusCreated, http.MethodPost, fmt.Sprintf("/api/households/%d/invites", h.ivanMe.Household.ID), nil, &inv)
	h.liya = env.client()
	h.liya.expect(http.StatusCreated, http.MethodPost, "/api/invites/"+inv.Token+"/accept", map[string]string{"display_name": "Лия"}, &h.liyaMe)

	var machines []machineDTO
	h.ivan.expect(http.StatusOK, http.MethodGet, "/api/machines", nil, &machines)
	h.hand = machines[0]
	h.ivan.expect(http.StatusCreated, http.MethodPost, "/api/machines", map[string]any{"name": "Bosch", "capacity_kg": 6}, &h.machine)
	h.ivan.expect(http.StatusOK, http.MethodPost, fmt.Sprintf("/api/machines/%d/apply-preset", h.machine.ID), nil, &h.machine)
	return h
}

func label(temp int, mode, bleach, tumble, natural string, iron int) map[string]any {
	return map[string]any{
		"wash": map[string]any{"max_temp_c": temp, "mode": mode}, "bleach": bleach,
		"dry": map[string]any{"tumble": tumble, "natural": natural}, "iron_max": iron,
		"professional": map[string]any{"dry_clean_allowed": true, "wet_clean_allowed": true},
	}
}

// ownersCase creates Ivan's black polo with print and Liya's black underwear, both dirty.
func ownersCase(t *testing.T, h household) (polo, briefs itemDTO) {
	t.Helper()
	polo = createItem(t, h.ivan, map[string]any{
		"name": "Поло FILA", "category": "polo", "color": "dark", "fabric": "cotton", "has_print": true, "state": "dirty",
		"care_label": label(30, "mild", "none", "none", "line", 2),
	})
	briefs = createItem(t, h.liya, map[string]any{
		"name": "Чёрное бельё", "category": "underwear", "color": "dark", "fabric": "cotton", "state": "dirty",
		"care_label": label(40, "normal", "non_chlorine", "low", "line", 0),
	})
	return polo, briefs
}

func getItemDTO(t *testing.T, c *client, id int64) itemDTO {
	t.Helper()
	var it itemDTO
	c.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/api/items/%d", id), nil, &it)
	return it
}

func planItems(t *testing.T, c *client, machineID int64, strategy string, ids ...int64) planResp {
	t.Helper()
	var res planResp
	c.expect(http.StatusCreated, http.MethodPost, "/api/plan", map[string]any{"item_ids": ids, "machine_id": machineID, "strategy": strategy}, &res)
	return res
}

func TestPlanPersistsLoads(t *testing.T) {
	env := newEnv(t)
	h := setupHousehold(t, env)
	polo, briefs := ownersCase(t, h)
	white := createItem(t, h.ivan, map[string]any{"name": "Белая рубашка", "category": "shirt", "color": "white", "fabric": "cotton", "state": "dirty"})
	blazer := createItem(t, h.ivan, map[string]any{"name": "Пиджак", "category": "blazer", "color": "dark", "fabric": "wool", "state": "dirty"})

	res := planItems(t, h.liya, h.machine.ID, "balanced", polo.ID, briefs.ID, white.ID, blazer.ID)
	if len(res.Loads) != 2 || len(res.NotWashable) != 1 || res.NotWashable[0].ItemID != blazer.ID ||
		!strings.Contains(res.NotWashable[0].Recommendation, "отпаривател") {
		t.Fatalf("plan = %+v", res)
	}
	var dark loadDTO
	for _, l := range res.Loads {
		if l.Status != "created" || l.MachineName != "Bosch" || l.Strategy != "balanced" || l.Rationale == "" {
			t.Fatalf("load = %+v", l)
		}
		if l.Color == "dark" {
			dark = l
		}
	}
	if len(dark.Items) != 2 || dark.TempC != 30 || dark.Mode != "mild" || dark.Program == nil || dark.Program.Name != "Деликатная" ||
		!strings.HasPrefix(dark.Rationale, "Ограничение задаёт «Поло FILA»: 30°, деликатная, без барабана") {
		t.Fatalf("dark load = %+v", dark)
	}
	for _, it := range dark.Items {
		if it.State != "in_load" || it.LoadID == nil || *it.LoadID != dark.ID {
			t.Fatalf("item not in load: %+v", it)
		}
	}
	if st := getItemDTO(t, h.ivan, blazer.ID).State; st != "dirty" {
		t.Fatalf("not washable item must stay in the basket: %s", st)
	}

	var active []loadDTO
	h.ivan.expect(http.StatusOK, http.MethodGet, "/api/loads", nil, &active)
	if len(active) != 2 {
		t.Fatalf("active = %d", len(active))
	}

	// Items already in a load cannot be planned again.
	if r := h.ivan.do(http.MethodPost, "/api/plan", map[string]any{"item_ids": []int64{polo.ID}, "machine_id": h.machine.ID, "strategy": "balanced"}); r.status != http.StatusConflict {
		t.Fatalf("replan in_load: %d", r.status)
	}

	// State survives a restart.
	env.reopen()
	h.ivan.expect(http.StatusOK, http.MethodGet, "/api/loads", nil, &active)
	if len(active) != 2 || active[0].Rationale != res.Loads[0].Rationale || len(active[0].Items) != len(res.Loads[0].Items) {
		t.Fatalf("after restart = %+v", active)
	}
	var one loadDTO
	h.ivan.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/api/loads/%d", dark.ID), nil, &one)
	if one.ID != dark.ID || one.Program.Name != "Деликатная" {
		t.Fatalf("get after restart = %+v", one)
	}
}

func TestPlanValidation(t *testing.T) {
	env := newEnv(t)
	h := setupHousehold(t, env)
	polo, _ := ownersCase(t, h)
	clean := createItem(t, h.ivan, map[string]any{"name": "Чистая", "category": "tshirt", "color": "white", "fabric": "cotton"})
	stranger, _ := env.signup("Чужой")

	cases := []struct {
		name string
		c    *client
		body map[string]any
		want int
	}{
		{"strategy", h.ivan, map[string]any{"item_ids": []int64{polo.ID}, "machine_id": h.machine.ID, "strategy": "fast"}, http.StatusUnprocessableEntity},
		{"no items", h.ivan, map[string]any{"item_ids": []int64{}, "machine_id": h.machine.ID, "strategy": "balanced"}, http.StatusUnprocessableEntity},
		{"no machine", h.ivan, map[string]any{"item_ids": []int64{polo.ID}, "machine_id": 9999, "strategy": "balanced"}, http.StatusUnprocessableEntity},
		{"unknown item", h.ivan, map[string]any{"item_ids": []int64{9999}, "machine_id": h.machine.ID, "strategy": "balanced"}, http.StatusUnprocessableEntity},
		{"clean item", h.ivan, map[string]any{"item_ids": []int64{clean.ID}, "machine_id": h.machine.ID, "strategy": "balanced"}, http.StatusConflict},
		{"foreign machine", stranger, map[string]any{"item_ids": []int64{polo.ID}, "machine_id": h.machine.ID, "strategy": "balanced"}, http.StatusUnprocessableEntity},
	}
	for _, tc := range cases {
		if r := tc.c.do(http.MethodPost, "/api/plan", tc.body); r.status != tc.want {
			t.Errorf("%s: %d, want %d (%s)", tc.name, r.status, tc.want, r.body)
		}
	}
}

func TestHandWashPlan(t *testing.T) {
	env := newEnv(t)
	h := setupHousehold(t, env)
	polo, briefs := ownersCase(t, h)
	res := planItems(t, h.ivan, h.hand.ID, "minimum", polo.ID, briefs.ID)
	if len(res.Loads) != 1 || !res.Loads[0].HandWash || res.Loads[0].Program != nil || len(res.Loads[0].HandSteps) == 0 {
		t.Fatalf("hand plan = %+v", res.Loads)
	}
}

func TestLoadLifecycle(t *testing.T) {
	env := newEnv(t)
	h := setupHousehold(t, env)
	polo, briefs := ownersCase(t, h)
	// Wear the polo once so that wear_count is non-zero before washing.
	h.ivan.expect(http.StatusOK, http.MethodPost, fmt.Sprintf("/api/items/%d/dirty", polo.ID), nil, nil)
	res := planItems(t, h.ivan, h.machine.ID, "balanced", polo.ID, briefs.ID)
	load := res.Loads[0]
	statusPath := fmt.Sprintf("/api/loads/%d/status", load.ID)

	var l loadDTO
	for _, step := range []string{"running", "drying"} {
		h.liya.expect(http.StatusOK, http.MethodPost, statusPath, map[string]string{"status": step}, &l)
		if l.Status != step {
			t.Fatalf("status = %s, want %s", l.Status, step)
		}
		if st := getItemDTO(t, h.ivan, polo.ID).State; st != "in_load" {
			t.Fatalf("%s: item state %s", step, st)
		}
	}
	// Invalid transition: drying → running.
	r := h.liya.do(http.MethodPost, statusPath, map[string]string{"status": "running"})
	if r.status != http.StatusConflict {
		t.Fatalf("invalid transition: %d %s", r.status, r.body)
	}
	h.liya.expect(http.StatusOK, http.MethodPost, statusPath, map[string]string{"status": "done"}, &l)
	for _, it := range l.Items {
		if it.State != "clean" || it.WearCount != 0 || it.LoadID != nil {
			t.Fatalf("done: item %+v", it)
		}
	}
	for _, bad := range []string{"cancelled", "running", "bogus", "archived"} {
		if r := h.liya.do(http.MethodPost, statusPath, map[string]string{"status": bad}); r.status != http.StatusConflict {
			t.Errorf("done → %s: %d", bad, r.status)
		}
	}

	// Archive moves the load to history.
	h.ivan.expect(http.StatusOK, http.MethodPost, fmt.Sprintf("/api/loads/%d/archive", load.ID), nil, &l)
	if l.Status != "archived" {
		t.Fatalf("archived status = %s", l.Status)
	}
	if r := h.ivan.do(http.MethodPost, fmt.Sprintf("/api/loads/%d/archive", load.ID), nil); r.status != http.StatusConflict {
		t.Fatalf("double archive: %d", r.status)
	}
	var active, history []loadDTO
	h.ivan.expect(http.StatusOK, http.MethodGet, "/api/loads", nil, &active)
	h.ivan.expect(http.StatusOK, http.MethodGet, "/api/loads?archived=true", nil, &history)
	if len(active) != 0 || len(history) != 1 || history[0].ID != load.ID || len(history[0].Items) != 2 {
		t.Fatalf("active %d, history %+v", len(active), history)
	}

	// History survives a restart.
	env.reopen()
	h.ivan.expect(http.StatusOK, http.MethodGet, "/api/loads?archived=true", nil, &history)
	if len(history) != 1 {
		t.Fatalf("history after restart = %d", len(history))
	}

	// Other households cannot change the load.
	stranger, _ := env.signup("Чужой")
	if r := stranger.do(http.MethodDelete, fmt.Sprintf("/api/loads/%d", load.ID), nil); r.status != http.StatusNotFound {
		t.Fatalf("foreign delete: %d", r.status)
	}
}

func TestCancelArchiveAndDeleteEffects(t *testing.T) {
	env := newEnv(t)
	h := setupHousehold(t, env)

	// cancelled → items dirty again.
	polo, briefs := ownersCase(t, h)
	load := planItems(t, h.ivan, h.machine.ID, "balanced", polo.ID, briefs.ID).Loads[0]
	var l loadDTO
	h.ivan.expect(http.StatusOK, http.MethodPost, fmt.Sprintf("/api/loads/%d/status", load.ID), map[string]string{"status": "running"}, nil)
	h.ivan.expect(http.StatusOK, http.MethodPost, fmt.Sprintf("/api/loads/%d/status", load.ID), map[string]string{"status": "cancelled"}, &l)
	if l.Status != "cancelled" || len(l.Items) != 2 {
		t.Fatalf("cancelled = %+v", l)
	}
	for _, id := range []int64{polo.ID, briefs.ID} {
		if it := getItemDTO(t, h.ivan, id); it.State != "dirty" || it.LoadID != nil {
			t.Fatalf("cancel: item %+v", it)
		}
	}
	// Editing an item while it sits in a load is refused (the load would go stale).
	inLoad := planItems(t, h.ivan, h.machine.ID, "balanced", polo.ID).Loads[0]
	if r := h.ivan.do(http.MethodPut, fmt.Sprintf("/api/items/%d", polo.ID), map[string]any{
		"name": "x", "category": "polo", "color": "dark", "fabric": "cotton",
	}); r.status != http.StatusConflict {
		t.Fatalf("edit in_load item: %d", r.status)
	}
	h.ivan.expect(http.StatusOK, http.MethodPost, fmt.Sprintf("/api/loads/%d/status", inLoad.ID), map[string]string{"status": "cancelled"}, nil)

	// Archiving a cancelled load leaves the (dirty) items alone and history marks it as cancelled.
	h.ivan.expect(http.StatusOK, http.MethodPost, fmt.Sprintf("/api/loads/%d/archive", load.ID), nil, &l)
	if !l.Cancelled || l.Status != "archived" {
		t.Fatalf("archived cancelled load = %+v", l)
	}
	if it := getItemDTO(t, h.ivan, polo.ID); it.State != "dirty" {
		t.Fatalf("archive of cancelled load changed item: %+v", it)
	}

	// archive of a created load → items clean.
	load = planItems(t, h.ivan, h.machine.ID, "balanced", polo.ID, briefs.ID).Loads[0]
	h.ivan.expect(http.StatusOK, http.MethodPost, fmt.Sprintf("/api/loads/%d/archive", load.ID), nil, &l)
	for _, it := range l.Items {
		if it.State != "clean" || it.WearCount != 0 {
			t.Fatalf("archive: item %+v", it)
		}
	}

	// delete → items clean.
	for _, id := range []int64{polo.ID, briefs.ID} {
		h.ivan.expect(http.StatusOK, http.MethodPost, fmt.Sprintf("/api/items/%d/dirty", id), nil, nil)
	}
	load = planItems(t, h.ivan, h.machine.ID, "balanced", polo.ID, briefs.ID).Loads[0]
	h.ivan.expect(http.StatusNoContent, http.MethodDelete, fmt.Sprintf("/api/loads/%d", load.ID), nil, nil)
	for _, id := range []int64{polo.ID, briefs.ID} {
		if it := getItemDTO(t, h.ivan, id); it.State != "clean" || it.WearCount != 0 || it.LoadID != nil {
			t.Fatalf("delete: item %+v", it)
		}
	}
	if r := h.ivan.do(http.MethodGet, fmt.Sprintf("/api/loads/%d", load.ID), nil); r.status != http.StatusNotFound {
		t.Fatalf("deleted load: %d", r.status)
	}
	if r := h.ivan.do(http.MethodDelete, fmt.Sprintf("/api/loads/%d", load.ID), nil); r.status != http.StatusNotFound {
		t.Fatalf("double delete: %d", r.status)
	}
}

func TestMoveItemBetweenLoads(t *testing.T) {
	env := newEnv(t)
	h := setupHousehold(t, env)
	towel := createItem(t, h.ivan, map[string]any{
		"name": "Тёмное полотенце", "category": "towel", "color": "dark", "fabric": "cotton", "state": "dirty",
		"care_label": label(60, "normal", "any", "normal", "line", 3),
	})
	sweater := createItem(t, h.ivan, map[string]any{
		"name": "Шерстяной свитер", "category": "sweater", "color": "dark", "fabric": "wool", "state": "dirty",
		"care_label": label(30, "very_mild", "none", "none", "flat", 1),
	})
	white := createItem(t, h.ivan, map[string]any{
		"name": "Белая футболка", "category": "tshirt", "color": "white", "fabric": "cotton", "state": "dirty",
	})
	res := planItems(t, h.ivan, h.machine.ID, "quality", towel.ID, sweater.ID, white.ID)
	if len(res.Loads) != 3 {
		t.Fatalf("quality must split towel and sweater: %d loads", len(res.Loads))
	}
	loadOf := func(id int64) loadDTO {
		for _, l := range res.Loads {
			if slices.ContainsFunc(l.Items, func(it itemDTO) bool { return it.ID == id }) {
				return l
			}
		}
		t.Fatalf("item %d not planned", id)
		return loadDTO{}
	}
	towelLoad, sweaterLoad, whiteLoad := loadOf(towel.ID), loadOf(sweater.ID), loadOf(white.ID)

	// Moving the towel into the wool load breaks the quality tolerance.
	var mv moveResp
	h.ivan.expect(http.StatusOK, http.MethodPatch, fmt.Sprintf("/api/loads/%d/items", towelLoad.ID),
		map[string]any{"item_id": towel.ID, "to_load_id": sweaterLoad.ID}, &mv)
	if mv.DeletedLoadID == nil || *mv.DeletedLoadID != towelLoad.ID || len(mv.Loads) != 1 {
		t.Fatalf("empty source must be deleted: %+v", mv)
	}
	target := mv.Loads[0]
	if target.ID != sweaterLoad.ID || len(target.Items) != 2 || target.TempC != 30 || target.Mode != "very_mild" ||
		target.Program == nil || target.Program.Name != "Шерсть" {
		t.Fatalf("target = %+v", target)
	}
	if len(mv.Conflicts) != 1 || !strings.Contains(mv.Conflicts[0], "«Тёмное полотенце» будет постирана слишком бережно") {
		t.Fatalf("conflicts = %v", mv.Conflicts)
	}
	if !slices.Contains(target.Warnings, mv.Conflicts[0]) {
		t.Fatalf("conflict must be stored in warnings: %v", target.Warnings)
	}
	if it := getItemDTO(t, h.ivan, towel.ID); it.LoadID == nil || *it.LoadID != sweaterLoad.ID {
		t.Fatalf("towel load_id = %v", it.LoadID)
	}

	// Moving the white t-shirt to the dark load: color conflict, source deleted.
	h.ivan.expect(http.StatusOK, http.MethodPatch, fmt.Sprintf("/api/loads/%d/items", whiteLoad.ID),
		map[string]any{"item_id": white.ID, "to_load_id": sweaterLoad.ID}, &mv)
	if !slices.ContainsFunc(mv.Conflicts, func(s string) bool { return strings.Contains(s, "разные цвета") }) {
		t.Fatalf("color conflict missing: %v", mv.Conflicts)
	}

	// Moving into a new load (to_load_id = null) recomputes both loads.
	h.ivan.expect(http.StatusOK, http.MethodPatch, fmt.Sprintf("/api/loads/%d/items", sweaterLoad.ID),
		map[string]any{"item_id": white.ID, "to_load_id": nil}, &mv)
	if mv.DeletedLoadID != nil || len(mv.Loads) != 2 || len(mv.Conflicts) != 0 {
		t.Fatalf("to new load = %+v", mv)
	}
	if src := mv.Loads[0]; src.ID != sweaterLoad.ID || len(src.Items) != 2 || slices.ContainsFunc(src.Warnings, func(s string) bool { return strings.Contains(s, "разные цвета") }) {
		t.Fatalf("source recomputed = %+v", src)
	}
	newLoad := mv.Loads[1]
	if newLoad.Status != "created" || len(newLoad.Items) != 1 || newLoad.Color != "white" || newLoad.Program == nil || newLoad.Rationale == "" {
		t.Fatalf("new load = %+v", newLoad)
	}

	// Errors.
	base := fmt.Sprintf("/api/loads/%d/items", sweaterLoad.ID)
	cases := []struct {
		name string
		path string
		body map[string]any
		want int
	}{
		{"item not in load", base, map[string]any{"item_id": white.ID, "to_load_id": newLoad.ID}, http.StatusNotFound},
		{"same load", base, map[string]any{"item_id": towel.ID, "to_load_id": sweaterLoad.ID}, http.StatusConflict},
		{"missing target", base, map[string]any{"item_id": towel.ID, "to_load_id": 9999}, http.StatusNotFound},
		{"missing source", "/api/loads/9999/items", map[string]any{"item_id": towel.ID}, http.StatusNotFound},
	}
	for _, tc := range cases {
		if r := h.ivan.do(http.MethodPatch, tc.path, tc.body); r.status != tc.want {
			t.Errorf("%s: %d, want %d (%s)", tc.name, r.status, tc.want, r.body)
		}
	}
	// Started loads cannot be edited.
	h.ivan.expect(http.StatusOK, http.MethodPost, fmt.Sprintf("/api/loads/%d/status", newLoad.ID), map[string]string{"status": "running"}, nil)
	if r := h.ivan.do(http.MethodPatch, base, map[string]any{"item_id": towel.ID, "to_load_id": newLoad.ID}); r.status != http.StatusConflict {
		t.Fatalf("move into running load: %d", r.status)
	}
	if it := getItemDTO(t, h.ivan, towel.ID); *it.LoadID != sweaterLoad.ID {
		t.Fatal("failed move must roll back")
	}
}
