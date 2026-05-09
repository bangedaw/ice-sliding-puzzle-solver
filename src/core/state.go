package core

type State struct{
	Pos Point
	NextCheckpoint int8
}

func InitialState(board *Board) State{
	return State{
		Pos: board.StartPos,
		NextCheckpoint: 0,
	}
}

func (s State) IsGoal(board *Board) bool{
	return s.Pos == board.GoalPos && int(s.NextCheckpoint) == board.NumberCount
}

func (s State) Key() uint64{
	return uint64(uint16(s.Pos.Row))<<48 |
	uint64(uint16(s.Pos.Col))<<32 |
	uint64(uint8(s.NextCheckpoint))<<24
}