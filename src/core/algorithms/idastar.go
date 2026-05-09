package algorithms

import "Tucil3_13524036/core"

const maxCost = 1<<62 - 1

func SolveIDAStar(board *core.Board, heuristic core.HeuristicFunc) *core.SolveResult{
	initState := core.InitialState(board)

	if initState.IsGoal(board){
		return &core.SolveResult{Found: true}
	}

	threshold := heuristic(board, initState)
	iterations := 0

	initNode := &core.SearchNode{
		State: initState,
		GCost: 0,
		HCost: threshold,
	}

	for {
		visited := make(map[uint64]bool, 64)
		visited[initState.Key()] = true

		found, next, goalNode := idaDFS(board, initNode, visited, threshold, heuristic, &iterations)

		if found{
			result := buildSolution(board, goalNode, iterations)
			return result
		}
		if next == maxCost{
			return &core.SolveResult{Found: false, Iterations: iterations}
		}

		threshold = next

		initNode.HCost = heuristic(board, initState)
	}
}

func idaDFS(
	board *core.Board,
	node *core.SearchNode,
	visited map[uint64]bool,
	threshold int,
	heuristic core.HeuristicFunc,
	iterations *int,
) (found bool, nextBound int, goalNode *core.SearchNode){
	f := node.FCost()

	if f > threshold{
		return false, f, nil
	}

	*iterations++

	if node.State.IsGoal(board){
		return true, threshold, node
	}

	minNext := maxCost

	for _, dir := range core.AllDirections{
		slide := core.Slide(board, node.State, dir)
		if slide.IsGameOver() || slide.IsNoMove(node.State.Pos){
			continue
		}

		childState := core.State{
			Pos: slide.LandPos,
			NextCheckpoint: slide.NewNextCheckpoint,
		}
		key := childState.Key()
		if visited[key]{
			continue
		}

		h := heuristic(board, childState)
		child := &core.SearchNode{
			State: childState,
			GCost: node.GCost + slide.MoveCost,
			HCost: h,
			Parent: node,
			Move: core.DirChars[dir],
		}

		visited[key] = true
		ok, t, goal := idaDFS(board, child, visited, threshold, heuristic, iterations)
		delete(visited, key)

		if ok {
			return true, threshold, goal
		}
		if t < minNext{
			minNext = t
		}
	}

	return false, minNext, nil
}