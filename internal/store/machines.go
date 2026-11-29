package store

import (
	"context"
	"errors"

	"github.com/Neiz-Kap/smart-laundry/internal/planner"
	"github.com/Neiz-Kap/smart-laundry/internal/store/db"
)

// HandWashMachineName is the name of the built-in hand-wash pseudo machine.
const HandWashMachineName = "Ручная стирка"

// HandWashBasinKg is the default basin capacity of the hand-wash machine.
const HandWashBasinKg = 2.0

// ErrProtected is returned when deleting the built-in hand-wash machine.
var ErrProtected = errors.New("protected")

// Machine is a machine row with its programs.
type Machine struct {
	db.Machine
	Programs []db.Program
}

// ProgramInput describes a program to save.
type ProgramInput struct {
	Name       string
	MaxTempC   int
	MaxSpin    int
	Mode       planner.ProgramMode
	HasPrewash bool
}

func createPrograms(ctx context.Context, q *db.Queries, machineID int64, programs []ProgramInput) ([]db.Program, error) {
	out := make([]db.Program, 0, len(programs))
	for i, p := range programs {
		row, err := q.CreateProgram(ctx, db.CreateProgramParams{
			MachineID:  machineID,
			Position:   int64(i),
			Name:       p.Name,
			MaxTempC:   int64(p.MaxTempC),
			MaxSpin:    int64(p.MaxSpin),
			Mode:       string(p.Mode),
			HasPrewash: p.HasPrewash,
		})
		if err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, nil
}

// CreateMachine creates a regular machine with its programs.
func (s *Store) CreateMachine(ctx context.Context, hh int64, name string, capacityKg float64, programs []ProgramInput) (Machine, error) {
	var m Machine
	err := s.Tx(ctx, func(q *db.Queries) error {
		row, err := q.CreateMachine(ctx, db.CreateMachineParams{HouseholdID: hh, Name: name, CapacityKg: capacityKg})
		if err != nil {
			return err
		}
		ps, err := createPrograms(ctx, q, row.ID, programs)
		if err != nil {
			return err
		}
		m = Machine{Machine: row, Programs: ps}
		return nil
	})
	return m, err
}

// CreateHandWashMachine creates the built-in hand-wash pseudo machine.
func CreateHandWashMachine(ctx context.Context, q *db.Queries, hh int64) (db.Machine, error) {
	return q.CreateMachine(ctx, db.CreateMachineParams{
		HouseholdID: hh, Name: HandWashMachineName, CapacityKg: HandWashBasinKg, IsHandWash: true,
	})
}

// UpdateMachine renames a machine, changes its capacity and replaces its programs.
// Programs of the hand-wash machine are always kept empty.
func (s *Store) UpdateMachine(ctx context.Context, hh, id int64, name string, capacityKg float64, programs []ProgramInput) (Machine, error) {
	var m Machine
	err := s.Tx(ctx, func(q *db.Queries) error {
		row, err := q.UpdateMachine(ctx, db.UpdateMachineParams{ID: id, HouseholdID: hh, Name: name, CapacityKg: capacityKg})
		if err != nil {
			return notFound(err)
		}
		if err := q.DeletePrograms(ctx, id); err != nil {
			return err
		}
		if row.IsHandWash {
			programs = nil
		}
		ps, err := createPrograms(ctx, q, id, programs)
		if err != nil {
			return err
		}
		m = Machine{Machine: row, Programs: ps}
		return nil
	})
	return m, err
}

// GetMachine returns a machine of household hh with its programs.
func (s *Store) GetMachine(ctx context.Context, hh, id int64) (Machine, error) {
	row, err := s.Q.GetMachine(ctx, db.GetMachineParams{ID: id, HouseholdID: hh})
	if err != nil {
		return Machine{}, notFound(err)
	}
	ps, err := s.Q.ListPrograms(ctx, id)
	if err != nil {
		return Machine{}, err
	}
	return Machine{Machine: row, Programs: ps}, nil
}

// ListMachines returns all machines of household hh, regular machines first.
func (s *Store) ListMachines(ctx context.Context, hh int64) ([]Machine, error) {
	rows, err := s.Q.ListMachines(ctx, hh)
	if err != nil {
		return nil, err
	}
	programs, err := s.Q.ListProgramsForHousehold(ctx, hh)
	if err != nil {
		return nil, err
	}
	byMachine := map[int64][]db.Program{}
	for _, p := range programs {
		byMachine[p.MachineID] = append(byMachine[p.MachineID], p)
	}
	out := make([]Machine, 0, len(rows))
	for _, r := range rows {
		ps := byMachine[r.ID]
		if ps == nil {
			ps = []db.Program{}
		}
		out = append(out, Machine{Machine: r, Programs: ps})
	}
	return out, nil
}

// DeleteMachine deletes a regular machine. The hand-wash machine is protected.
func (s *Store) DeleteMachine(ctx context.Context, hh, id int64) error {
	m, err := s.Q.GetMachine(ctx, db.GetMachineParams{ID: id, HouseholdID: hh})
	if err != nil {
		return notFound(err)
	}
	if m.IsHandWash {
		return ErrProtected
	}
	_, err = s.Q.DeleteMachine(ctx, db.DeleteMachineParams{ID: id, HouseholdID: hh})
	return err
}

// PlannerMachine converts a machine into planner input.
func PlannerMachine(m Machine) planner.Machine {
	out := planner.Machine{
		ID:         m.ID,
		Name:       m.Name,
		CapacityKg: m.CapacityKg,
		HandWash:   m.IsHandWash,
		Programs:   make([]planner.Program, 0, len(m.Programs)),
	}
	for _, p := range m.Programs {
		out.Programs = append(out.Programs, planner.Program{
			ID:         p.ID,
			Name:       p.Name,
			MaxTempC:   int(p.MaxTempC),
			MaxSpin:    int(p.MaxSpin),
			Mode:       planner.ProgramMode(p.Mode),
			HasPrewash: p.HasPrewash,
		})
	}
	return out
}
