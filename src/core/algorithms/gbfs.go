package algorithms

import "Tucil3_13524036/core"

func SolveGBFS(board *core.Board, heuristic core.HeuristicFunc) *core.SolveResult{
	initState := core.InitialState(board)

	if initState.IsGoal(board){
		return &core.SolveResult{Found: true}
	}

	pq := core.NewPQByH()
	visited := make(map[uint64]bool)

	pq.PushNode(&core.SearchNode{
		State: initState,
		GCost: 0,
		HCost: heuristic(board, initState),
	})

	iterations := 0

	for pq.Len() > 0{
		node := pq.PopNode()
		key := node.State.Key()

		if visited[key]{
			continue
		}
		visited[key] = true 
		iterations++

		if node.State.IsGoal(board){
			return buildSolution(board, node, iterations)
		}

		for _, succ := range expand(board, node, heuristic){
			if !visited[succ.State.Key()]{
				pq.PushNode(succ)
			}
		}
	}

	return &core.SolveResult{Found: false, Iterations: iterations}
}