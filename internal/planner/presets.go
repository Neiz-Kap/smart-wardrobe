package planner

// TypicalPrograms is a typical program set of a household washing machine
// offered to the user as a preset. IDs are zero: they are assigned on save.
func TypicalPrograms() []Program {
	return []Program{
		{Name: "Хлопок", MaxTempC: 90, MaxSpin: 1400, Mode: ProgramNormal, HasPrewash: true},
		{Name: "Синтетика", MaxTempC: 60, MaxSpin: 1000, Mode: ProgramMild},
		{Name: "Деликатная", MaxTempC: 40, MaxSpin: 800, Mode: ProgramMild},
		{Name: "Шерсть", MaxTempC: 40, MaxSpin: 800, Mode: ProgramWool},
		{Name: "Ручная", MaxTempC: 30, MaxSpin: 600, Mode: ProgramHand},
		{Name: "Быстрая", MaxTempC: 40, MaxSpin: 1000, Mode: ProgramQuick},
		{Name: "Спорт", MaxTempC: 40, MaxSpin: 800, Mode: ProgramSport},
	}
}
