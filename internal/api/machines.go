package api

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/Neiz-Kap/smart-laundry/internal/planner"
	"github.com/Neiz-Kap/smart-laundry/internal/store"
)

type programDTO struct {
	ID         int64               `json:"id"`
	Name       string              `json:"name"`
	MaxTempC   int                 `json:"max_temp_c"`
	MaxSpin    int                 `json:"max_spin"`
	Mode       planner.ProgramMode `json:"mode"`
	HasPrewash bool                `json:"has_prewash"`
}

type machineDTO struct {
	ID         int64        `json:"id"`
	Name       string       `json:"name"`
	CapacityKg float64      `json:"capacity_kg"`
	IsHandWash bool         `json:"is_hand_wash"`
	Programs   []programDTO `json:"programs"`
}

func toMachineDTO(m store.Machine) machineDTO {
	out := machineDTO{ID: m.ID, Name: m.Name, CapacityKg: m.CapacityKg, IsHandWash: m.IsHandWash, Programs: []programDTO{}}
	for _, p := range m.Programs {
		out.Programs = append(out.Programs, programDTO{
			ID: p.ID, Name: p.Name, MaxTempC: int(p.MaxTempC), MaxSpin: int(p.MaxSpin),
			Mode: planner.ProgramMode(p.Mode), HasPrewash: p.HasPrewash,
		})
	}
	return out
}

type programInput struct {
	Name       string              `json:"name"`
	MaxTempC   int                 `json:"max_temp_c"`
	MaxSpin    int                 `json:"max_spin"`
	Mode       planner.ProgramMode `json:"mode"`
	HasPrewash bool                `json:"has_prewash"`
}

type machineInput struct {
	Name       string         `json:"name"`
	CapacityKg float64        `json:"capacity_kg"`
	Programs   []programInput `json:"programs"`
}

const maxPrograms = 30

func validateMachine(in machineInput, handWash bool) (string, []store.ProgramInput, string) {
	name, ok := cleanName(in.Name, 60)
	if !ok {
		return "", nil, "укажите название машины (до 60 символов)"
	}
	minCap := 0.5
	if handWash {
		minCap = 0.1
	}
	if in.CapacityKg < minCap || in.CapacityKg > 20 {
		return "", nil, fmt.Sprintf("вместимость — от %.1f до 20 кг", minCap)
	}
	if len(in.Programs) > maxPrograms {
		return "", nil, fmt.Sprintf("не больше %d программ", maxPrograms)
	}
	programs := make([]store.ProgramInput, 0, len(in.Programs))
	for i, p := range in.Programs {
		pname, ok := cleanName(p.Name, 40)
		switch {
		case !ok:
			return "", nil, fmt.Sprintf("программа %d: укажите название (до 40 символов)", i+1)
		case p.MaxTempC < 0 || p.MaxTempC > 95:
			return "", nil, fmt.Sprintf("программа «%s»: температура от 0 до 95", pname)
		case p.MaxSpin < 0 || p.MaxSpin > 2000:
			return "", nil, fmt.Sprintf("программа «%s»: отжим от 0 до 2000 об/мин", pname)
		case !p.Mode.Valid():
			return "", nil, fmt.Sprintf("программа «%s»: неизвестный режим", pname)
		}
		programs = append(programs, store.ProgramInput{
			Name: pname, MaxTempC: p.MaxTempC, MaxSpin: p.MaxSpin, Mode: p.Mode, HasPrewash: p.HasPrewash,
		})
	}
	return name, programs, ""
}

func (s *Server) loadMachine(w http.ResponseWriter, r *http.Request) (store.Machine, bool) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusNotFound, "машина не найдена")
		return store.Machine{}, false
	}
	m, err := s.Store.GetMachine(r.Context(), currentUser(r).HouseholdID, id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "машина не найдена")
		return store.Machine{}, false
	}
	if err != nil {
		s.internalError(w, r, err)
		return store.Machine{}, false
	}
	return m, true
}

func (s *Server) listMachines(w http.ResponseWriter, r *http.Request) {
	ms, err := s.Store.ListMachines(r.Context(), currentUser(r).HouseholdID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	out := make([]machineDTO, 0, len(ms))
	for _, m := range ms {
		out = append(out, toMachineDTO(m))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) createMachine(w http.ResponseWriter, r *http.Request) {
	var in machineInput
	if !decodeJSON(w, r, &in) {
		return
	}
	name, programs, msg := validateMachine(in, false)
	if msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	m, err := s.Store.CreateMachine(r.Context(), currentUser(r).HouseholdID, name, in.CapacityKg, programs)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toMachineDTO(m))
}

func (s *Server) getMachine(w http.ResponseWriter, r *http.Request) {
	if m, ok := s.loadMachine(w, r); ok {
		writeJSON(w, http.StatusOK, toMachineDTO(m))
	}
}

func (s *Server) updateMachine(w http.ResponseWriter, r *http.Request) {
	cur, ok := s.loadMachine(w, r)
	if !ok {
		return
	}
	var in machineInput
	if !decodeJSON(w, r, &in) {
		return
	}
	if cur.IsHandWash && len(in.Programs) > 0 {
		writeError(w, http.StatusUnprocessableEntity, "у ручной стирки нет программ")
		return
	}
	name, programs, msg := validateMachine(in, cur.IsHandWash)
	if msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	m, err := s.Store.UpdateMachine(r.Context(), cur.HouseholdID, cur.ID, name, in.CapacityKg, programs)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toMachineDTO(m))
}

func (s *Server) deleteMachine(w http.ResponseWriter, r *http.Request) {
	cur, ok := s.loadMachine(w, r)
	if !ok {
		return
	}
	err := s.Store.DeleteMachine(r.Context(), cur.HouseholdID, cur.ID)
	if errors.Is(err, store.ErrProtected) {
		writeError(w, http.StatusConflict, "встроенную «Ручную стирку» удалить нельзя")
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func typicalPrograms() []programDTO {
	ps := planner.TypicalPrograms()
	out := make([]programDTO, 0, len(ps))
	for _, p := range ps {
		out = append(out, programDTO{Name: p.Name, MaxTempC: p.MaxTempC, MaxSpin: p.MaxSpin, Mode: p.Mode, HasPrewash: p.HasPrewash})
	}
	return out
}

func (s *Server) programPresets(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, typicalPrograms())
}

// applyPreset replaces the machine's programs with the typical set.
func (s *Server) applyPreset(w http.ResponseWriter, r *http.Request) {
	cur, ok := s.loadMachine(w, r)
	if !ok {
		return
	}
	if cur.IsHandWash {
		writeError(w, http.StatusConflict, "у ручной стирки нет программ")
		return
	}
	programs := make([]store.ProgramInput, 0)
	for _, p := range planner.TypicalPrograms() {
		programs = append(programs, store.ProgramInput{Name: p.Name, MaxTempC: p.MaxTempC, MaxSpin: p.MaxSpin, Mode: p.Mode, HasPrewash: p.HasPrewash})
	}
	m, err := s.Store.UpdateMachine(r.Context(), cur.HouseholdID, cur.ID, cur.Name, cur.CapacityKg, programs)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toMachineDTO(m))
}
