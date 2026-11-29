package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestMachinesCRUD(t *testing.T) {
	env := newEnv(t)
	c, _ := env.signup("Иван")

	var list []machineDTO
	c.expect(http.StatusOK, http.MethodGet, "/api/machines", nil, &list)
	if len(list) != 1 || !list[0].IsHandWash || list[0].Name != "Ручная стирка" || len(list[0].Programs) != 0 {
		t.Fatalf("new household machines = %+v", list)
	}
	hand := list[0]

	var m machineDTO
	c.expect(http.StatusCreated, http.MethodPost, "/api/machines", map[string]any{
		"name": "Bosch", "capacity_kg": 7,
		"programs": []map[string]any{
			{"name": "Хлопок", "max_temp_c": 90, "max_spin": 1400, "mode": "normal", "has_prewash": true},
			{"name": "Шерсть", "max_temp_c": 40, "max_spin": 800, "mode": "wool"},
		},
	}, &m)
	if m.ID == 0 || m.Name != "Bosch" || m.CapacityKg != 7 || m.IsHandWash || len(m.Programs) != 2 ||
		m.Programs[0].Name != "Хлопок" || !m.Programs[0].HasPrewash || m.Programs[1].Mode != "wool" {
		t.Fatalf("created = %+v", m)
	}

	var got machineDTO
	c.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/api/machines/%d", m.ID), nil, &got)
	if got.ID != m.ID || len(got.Programs) != 2 {
		t.Fatalf("get = %+v", got)
	}

	var upd machineDTO
	c.expect(http.StatusOK, http.MethodPut, fmt.Sprintf("/api/machines/%d", m.ID), map[string]any{
		"name": "Bosch Serie 6", "capacity_kg": 8,
		"programs": []map[string]any{{"name": "Синтетика", "max_temp_c": 60, "max_spin": 1000, "mode": "mild"}},
	}, &upd)
	if upd.Name != "Bosch Serie 6" || upd.CapacityKg != 8 || len(upd.Programs) != 1 || upd.Programs[0].Name != "Синтетика" {
		t.Fatalf("update = %+v", upd)
	}

	c.expect(http.StatusOK, http.MethodGet, "/api/machines", nil, &list)
	if len(list) != 2 || list[0].ID != m.ID || !list[1].IsHandWash {
		t.Fatalf("list = %+v", list)
	}

	c.expect(http.StatusNoContent, http.MethodDelete, fmt.Sprintf("/api/machines/%d", m.ID), nil, nil)
	if r := c.do(http.MethodGet, fmt.Sprintf("/api/machines/%d", m.ID), nil); r.status != http.StatusNotFound {
		t.Fatalf("deleted machine: %d", r.status)
	}

	// The built-in hand-wash machine cannot be deleted but can be renamed/resized.
	r := c.do(http.MethodDelete, fmt.Sprintf("/api/machines/%d", hand.ID), nil)
	if r.status != http.StatusConflict || !strings.Contains(r.errMsg(t), "Ручную стирку") {
		t.Fatalf("delete hand-wash: %d %s", r.status, r.body)
	}
	c.expect(http.StatusOK, http.MethodPut, fmt.Sprintf("/api/machines/%d", hand.ID),
		map[string]any{"name": "Таз", "capacity_kg": 1.5}, &upd)
	if upd.Name != "Таз" || upd.CapacityKg != 1.5 || !upd.IsHandWash {
		t.Fatalf("hand update = %+v", upd)
	}
	if r := c.do(http.MethodPut, fmt.Sprintf("/api/machines/%d", hand.ID), map[string]any{
		"name": "Таз", "capacity_kg": 1.5, "programs": []map[string]any{{"name": "x", "max_temp_c": 30, "max_spin": 0, "mode": "hand"}},
	}); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("hand programs: %d", r.status)
	}
	c.expect(http.StatusOK, http.MethodGet, "/api/machines", nil, &list)
	if len(list) != 1 || !list[0].IsHandWash {
		t.Fatalf("hand-wash machine must remain: %+v", list)
	}

	// Other households cannot touch the machine.
	stranger, _ := env.signup("Чужой")
	if r := stranger.do(http.MethodDelete, fmt.Sprintf("/api/machines/%d", hand.ID), nil); r.status != http.StatusNotFound {
		t.Fatalf("foreign delete: %d", r.status)
	}
}

func TestMachineValidation(t *testing.T) {
	env := newEnv(t)
	c, _ := env.signup("Иван")
	prog := func(mut func(map[string]any)) map[string]any {
		p := map[string]any{"name": "Хлопок", "max_temp_c": 60, "max_spin": 1000, "mode": "normal"}
		if mut != nil {
			mut(p)
		}
		return p
	}
	cases := []struct {
		name string
		body map[string]any
		want string
	}{
		{"no name", map[string]any{"name": "", "capacity_kg": 6}, "название"},
		{"no capacity", map[string]any{"name": "M", "capacity_kg": 0}, "вместимость"},
		{"huge capacity", map[string]any{"name": "M", "capacity_kg": 25}, "вместимость"},
		{"program name", map[string]any{"name": "M", "capacity_kg": 6, "programs": []any{prog(func(p map[string]any) { p["name"] = "" })}}, "программа 1"},
		{"program temp", map[string]any{"name": "M", "capacity_kg": 6, "programs": []any{prog(func(p map[string]any) { p["max_temp_c"] = 100 })}}, "температура"},
		{"program spin", map[string]any{"name": "M", "capacity_kg": 6, "programs": []any{prog(func(p map[string]any) { p["max_spin"] = 3000 })}}, "отжим"},
		{"program mode", map[string]any{"name": "M", "capacity_kg": 6, "programs": []any{prog(func(p map[string]any) { p["mode"] = "turbo" })}}, "режим"},
	}
	for _, tc := range cases {
		r := c.do(http.MethodPost, "/api/machines", tc.body)
		if r.status != http.StatusUnprocessableEntity || !strings.Contains(r.errMsg(t), tc.want) {
			t.Errorf("%s: %d %s", tc.name, r.status, r.body)
		}
	}
	many := make([]any, maxPrograms+1)
	for i := range many {
		many[i] = prog(nil)
	}
	if r := c.do(http.MethodPost, "/api/machines", map[string]any{"name": "M", "capacity_kg": 6, "programs": many}); r.status != http.StatusUnprocessableEntity {
		t.Errorf("too many programs: %d", r.status)
	}
	if r := c.do(http.MethodPut, "/api/machines/999", map[string]any{"name": "M", "capacity_kg": 6}); r.status != http.StatusNotFound {
		t.Errorf("update missing: %d", r.status)
	}
}

func TestProgramPresets(t *testing.T) {
	env := newEnv(t)
	c, _ := env.signup("Иван")

	var presets []programDTO
	c.expect(http.StatusOK, http.MethodGet, "/api/machines/presets/programs", nil, &presets)
	names := []string{}
	for _, p := range presets {
		names = append(names, p.Name)
	}
	if strings.Join(names, ",") != "Хлопок,Синтетика,Деликатная,Шерсть,Ручная,Быстрая,Спорт" {
		t.Fatalf("presets = %v", names)
	}

	var m machineDTO
	c.expect(http.StatusCreated, http.MethodPost, "/api/machines", map[string]any{"name": "LG", "capacity_kg": 6}, &m)
	if len(m.Programs) != 0 {
		t.Fatalf("new machine programs = %+v", m.Programs)
	}
	c.expect(http.StatusOK, http.MethodPost, fmt.Sprintf("/api/machines/%d/apply-preset", m.ID), nil, &m)
	if len(m.Programs) != 7 || m.Programs[0].Name != "Хлопок" || m.Programs[0].ID == 0 || m.Name != "LG" {
		t.Fatalf("after preset = %+v", m)
	}
	// Applying twice replaces rather than duplicates.
	c.expect(http.StatusOK, http.MethodPost, fmt.Sprintf("/api/machines/%d/apply-preset", m.ID), nil, &m)
	if len(m.Programs) != 7 {
		t.Fatalf("preset duplicated: %d", len(m.Programs))
	}

	var list []machineDTO
	c.expect(http.StatusOK, http.MethodGet, "/api/machines", nil, &list)
	hand := list[len(list)-1]
	if r := c.do(http.MethodPost, fmt.Sprintf("/api/machines/%d/apply-preset", hand.ID), nil); r.status != http.StatusConflict {
		t.Fatalf("preset on hand-wash: %d", r.status)
	}
}
