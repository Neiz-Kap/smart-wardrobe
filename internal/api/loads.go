package api

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/oneivan/smart-laundry/internal/care"
	"github.com/oneivan/smart-laundry/internal/planner"
	"github.com/oneivan/smart-laundry/internal/store"
	"github.com/oneivan/smart-laundry/internal/store/db"
)

type loadDTO struct {
	ID           int64            `json:"id"`
	Position     int64            `json:"position"`
	Status       string           `json:"status"`
	Cancelled    bool             `json:"cancelled"`
	Strategy     planner.Strategy `json:"strategy"`
	HeavySoil    bool             `json:"heavy_soil"`
	MachineID    *int64           `json:"machine_id"`
	MachineName  string           `json:"machine_name"`
	Program      *planner.Program `json:"program"`
	TempC        int              `json:"temp_c"`
	Mode         care.WashMode    `json:"mode"`
	SpinRPM      int              `json:"spin_rpm"`
	HandWash     bool             `json:"hand_wash"`
	Color        care.ColorGroup  `json:"color"`
	Bleeds       bool             `json:"bleeds"`
	WeightG      int              `json:"weight_g"`
	CapacityG    int              `json:"capacity_g"`
	Label        care.Label       `json:"care_label"`
	Detergent    []string         `json:"detergent"`
	PreTreatment []string         `json:"pre_treatment"`
	Drying       planner.Drying   `json:"drying"`
	HandSteps    []string         `json:"hand_steps"`
	Warnings     []string         `json:"warnings"`
	Rationale    string           `json:"rationale"`
	LimitingItem int64            `json:"limiting_item_id"`
	Items        []itemDTO        `json:"items"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func toLoadDTO(l store.Load) loadDTO {
	p := l.Plan
	out := loadDTO{
		ID: l.ID, Position: l.Position, Status: l.Status, Cancelled: l.Cancelled, Strategy: planner.Strategy(l.Strategy), HeavySoil: l.HeavySoil,
		MachineID: l.MachineID, MachineName: l.MachineName, Program: p.Program, TempC: p.TempC, Mode: p.Mode,
		SpinRPM: p.SpinRPM, HandWash: p.HandWash, Color: p.Color, Bleeds: p.Bleeds, WeightG: p.WeightG,
		CapacityG: p.CapacityG, Label: p.Label, Detergent: nonNil(p.Detergent), PreTreatment: nonNil(p.PreTreatment),
		Drying: p.Drying, HandSteps: nonNil(p.HandSteps), Warnings: nonNil(p.Warnings), Rationale: p.Rationale,
		LimitingItem: p.LimitingItemID, Items: make([]itemDTO, 0, len(l.Items)), CreatedAt: l.CreatedAt, UpdatedAt: l.UpdatedAt,
	}
	out.Drying.Steps = nonNil(out.Drying.Steps)
	for _, it := range l.Items {
		out.Items = append(out.Items, toItemDTO(it))
	}
	return out
}

func toLoadDTOs(ls []store.Load) []loadDTO {
	out := make([]loadDTO, 0, len(ls))
	for _, l := range ls {
		out = append(out, toLoadDTO(l))
	}
	return out
}

type planReq struct {
	ItemIDs   []int64          `json:"item_ids"`
	MachineID int64            `json:"machine_id"`
	Strategy  planner.Strategy `json:"strategy"`
	HeavySoil bool             `json:"heavy_soil"`
}

type planResp struct {
	Loads       []loadDTO             `json:"loads"`
	NotWashable []planner.NotWashable `json:"not_washable"`
}

func (s *Server) owners(r *http.Request) (map[int64]string, error) {
	users, err := s.Store.Q.ListUsers(r.Context(), currentUser(r).HouseholdID)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]string, len(users))
	for _, u := range users {
		out[u.ID] = u.DisplayName
	}
	return out, nil
}

func (s *Server) plan(w http.ResponseWriter, r *http.Request) {
	var req planReq
	if !decodeJSON(w, r, &req) {
		return
	}
	hh := currentUser(r).HouseholdID
	if !req.Strategy.Valid() {
		writeError(w, http.StatusUnprocessableEntity, "стратегия: quality, balanced или minimum")
		return
	}
	if len(req.ItemIDs) == 0 {
		writeError(w, http.StatusUnprocessableEntity, "выберите вещи для стирки")
		return
	}
	m, err := s.Store.GetMachine(r.Context(), hh, req.MachineID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusUnprocessableEntity, "выберите машину")
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	rows, err := s.Store.Q.ListItemsByIDs(r.Context(), db.ListItemsByIDsParams{HouseholdID: hh, Ids: req.ItemIDs})
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	found := map[int64]bool{}
	for _, it := range rows {
		found[it.ID] = true
		if it.State != store.StateDirty {
			writeError(w, http.StatusConflict, fmt.Sprintf("«%s» не в корзине грязного", it.Name))
			return
		}
	}
	for _, id := range req.ItemIDs {
		if !found[id] {
			writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("вещь #%d не найдена", id))
			return
		}
	}
	owners, err := s.owners(r)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	res, err := planner.PlanWith(store.PlannerItems(rows, owners), store.PlannerMachine(m), req.Strategy,
		planner.Options{HeavySoil: req.HeavySoil})
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	newLoads := make([]store.NewLoad, 0, len(res.Loads))
	for _, l := range res.Loads {
		newLoads = append(newLoads, store.NewLoad{
			MachineID: &m.ID, MachineName: m.Name, Strategy: req.Strategy, HeavySoil: req.HeavySoil, Plan: l,
		})
	}
	saved, err := s.Store.CreateLoads(r.Context(), hh, newLoads)
	if errors.Is(err, store.ErrItemNotDirty) {
		writeError(w, http.StatusConflict, "часть вещей уже разложена по заходам — обновите корзину")
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, planResp{Loads: toLoadDTOs(saved), NotWashable: res.NotWashable})
}

func (s *Server) listLoads(w http.ResponseWriter, r *http.Request) {
	archived := r.URL.Query().Get("archived") == "true"
	ls, err := s.Store.ListLoads(r.Context(), currentUser(r).HouseholdID, archived)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toLoadDTOs(ls))
}

func (s *Server) getLoad(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusNotFound, "заход не найден")
		return
	}
	l, err := s.Store.GetLoad(r.Context(), currentUser(r).HouseholdID, id)
	if !s.loadResult(w, r, err) {
		return
	}
	writeJSON(w, http.StatusOK, toLoadDTO(l))
}

// loadResult maps store errors of load operations to HTTP responses and
// reports whether the operation succeeded.
func (s *Server) loadResult(w http.ResponseWriter, r *http.Request, err error) bool {
	switch {
	case err == nil:
		return true
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "заход или вещь не найдены")
	case errors.Is(err, store.ErrInvalidTransition):
		writeError(w, http.StatusConflict, "такой переход статуса невозможен")
	case errors.Is(err, store.ErrNotEditable):
		writeError(w, http.StatusConflict, "менять состав можно только у ещё не запущенного захода")
	case errors.Is(err, store.ErrMachineGone):
		writeError(w, http.StatusConflict, "машина этого захода удалена — разбейте корзину заново")
	default:
		s.internalError(w, r, err)
	}
	return false
}

type statusReq struct {
	Status string `json:"status"`
}

func (s *Server) setLoadStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusNotFound, "заход не найден")
		return
	}
	var req statusReq
	if !decodeJSON(w, r, &req) {
		return
	}
	l, err := s.Store.SetLoadStatus(r.Context(), currentUser(r).HouseholdID, id, req.Status)
	if !s.loadResult(w, r, err) {
		return
	}
	writeJSON(w, http.StatusOK, toLoadDTO(l))
}

func (s *Server) archiveLoad(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusNotFound, "заход не найден")
		return
	}
	l, err := s.Store.ArchiveLoad(r.Context(), currentUser(r).HouseholdID, id)
	if !s.loadResult(w, r, err) {
		return
	}
	writeJSON(w, http.StatusOK, toLoadDTO(l))
}

func (s *Server) deleteLoad(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusNotFound, "заход не найден")
		return
	}
	if !s.loadResult(w, r, s.Store.DeleteLoad(r.Context(), currentUser(r).HouseholdID, id)) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type moveReq struct {
	ItemID int64 `json:"item_id"`
	// ToLoadID is the target load; null moves the item into a new load.
	ToLoadID *int64 `json:"to_load_id"`
}

type moveResp struct {
	Loads         []loadDTO `json:"loads"`
	DeletedLoadID *int64    `json:"deleted_load_id"`
	Conflicts     []string  `json:"conflicts"`
}

func (s *Server) moveLoadItem(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusNotFound, "заход не найден")
		return
	}
	var req moveReq
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := s.Store.MoveItem(r.Context(), currentUser(r).HouseholdID, id, req.ItemID, req.ToLoadID)
	if !s.loadResult(w, r, err) {
		return
	}
	writeJSON(w, http.StatusOK, moveResp{Loads: toLoadDTOs(res.Loads), DeletedLoadID: res.DeletedLoadID, Conflicts: nonNil(res.Conflicts)})
}
