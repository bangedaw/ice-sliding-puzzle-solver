package core

import "math"

type HeuristicFunc func(board *Board, state State) int

func GetHeuristic(h HeuristicType) HeuristicFunc {
	switch h {
	case HeuristicH1:
		return H1Manhattan
	case HeuristicH2:
		return H2CheckpointChain
	case HeuristicH3:
		return H3Euclidean
	default:
		return H2CheckpointChain
	}
}

func H1Manhattan(board *Board, state State) int {
	nextCP := int(state.NextCheckpoint)
	if nextCP >= board.NumberCount {
		return manhattan(state.Pos, board.GoalPos)
	}
	return manhattan(state.Pos, board.NumberPos[nextCP])
}

func H2CheckpointChain(board *Board, state State) int {
	nextCP := int(state.NextCheckpoint)
	numCount := board.NumberCount

	if nextCP >= numCount {
		return manhattan(state.Pos, board.GoalPos)
	}

	h := manhattan(state.Pos, board.NumberPos[nextCP])

	for i := nextCP; i < numCount-1; i++ {
		h += manhattan(board.NumberPos[i], board.NumberPos[i+1])
	}

	h += manhattan(board.NumberPos[numCount-1], board.GoalPos)

	return h
}

func H3Euclidean(board *Board, state State) int {
	nextCP := int(state.NextCheckpoint)
	var target Point
	if nextCP >= board.NumberCount {
		target = board.GoalPos
	} else {
		target = board.NumberPos[nextCP]
	}
	dr := float64(state.Pos.Row - target.Row)
	dc := float64(state.Pos.Col - target.Col)
	return int(math.Sqrt(dr*dr + dc*dc))
}

func manhattan(a, b Point) int {
	return iabs(a.Row-b.Row) + iabs(a.Col-b.Col)
}

func iabs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
