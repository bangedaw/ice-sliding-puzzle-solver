package algorithms

import "Tucil3_13524036/core"

func SolveAStar(board *core.Board, heuristic core.HeuristicFunc) *core.SolveResult{
	initState := core.InitialState(board)

	if initState.IsGoal(board){
		return &core.SolveResult{Found: true}
	}

	pq := core.NewPQByF()

	bestG := make(map[uint64]int)

	initKey := initState.Key()
	bestG[initKey] = 0
	pq.PushNode(&core.SearchNode{
		State: initState,
		GCost: 0,
		HCost: heuristic(board, initState),
	})

	iterations := 0

	for pq.Len() > 0{
		node := pq.PopNode()
		key := node.State.Key()

		if best, ok := bestG[key]; ok && node.GCost > best{
			continue
		}

		iterations++

		if node.State.IsGoal(board){
			return buildSolution(board, node, iterations)
		}

		for _, succ := range expand(board, node, heuristic){
			sk := succ.State.Key()
			if best, ok := bestG[sk]; !ok || succ.GCost < best{
				bestG[sk] = succ.GCost
				pq.PushNode(succ)
			}
		}
	}

	return &core.SolveResult{Found: false, Iterations: iterations}
}