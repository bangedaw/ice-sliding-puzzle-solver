package algorithms

import (
	"Tucil3_13524036/core"
)

func expand(board *core.Board, node *core.SearchNode, heuristic core.HeuristicFunc) []*core.SearchNode{
	successors := make([]*core.SearchNode, 0, 4)

	for _, dir := range core.AllDirections{
		slide := core.Slide(board, node.State, dir)

		if slide.IsGameOver(){
			continue
		}
		if slide.IsNoMove(node.State.Pos){
			continue
		}
		
		newState := core.State{
			Pos: slide.LandPos,
			NextCheckpoint: slide.NewNextCheckpoint,
		}

		var h int
		if heuristic != nil{
			h = heuristic(board, newState)
		}

		successors = append(successors, &core.SearchNode{
			State: newState,
			GCost: node.GCost + slide.MoveCost,
			HCost: h,
			Parent: node,
			Move: core.DirChars[dir],
		})
	}
	return successors
}

func buildSolution(board *core.Board, goalNode *core.SearchNode, iterations int) *core.SolveResult{
	chain := make([]*core.SearchNode, 0, 16)
	for n := goalNode; n != nil; n = n.Parent{
		chain = append(chain, n)
	}

	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1{
		chain[i], chain[j] = chain[j], chain[i]
	}

	result := &core.SolveResult{
		Found: true,
		Iterations: iterations,
		Steps: make([]core.SolutionStep, 0, len(chain)-1),
	}

	for i := 1; i < len(chain); i++{
		parent := chain[i-1]
		child := chain[i]

		dir := core.CharToDir[child.Move]
		slide := core.Slide(board, parent.State, dir)

		path := make([]core.Point, len(slide.TilesCrossed))
		copy(path, slide.TilesCrossed)

		result.Steps = append(result.Steps, core.SolutionStep{
			Move: child.Move,
			StateBefore: parent.State,
			StateAfter: child.State,
			Path: path,
			MoveCost: slide.MoveCost,
		})
		result.TotalCost += slide.MoveCost
	}

	return result
}