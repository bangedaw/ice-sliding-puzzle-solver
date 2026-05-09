package algorithms

import(
	"time"
	"Tucil3_13524036/core"
)

type SolveConfig struct{
	Algorithm core.AlgorithmType
	Heuristic core.HeuristicType
}

func Solve(board *core.Board, cfg SolveConfig) *core.SolveResult{
	heuristic := core.GetHeuristic(cfg.Heuristic)

	start := time.Now()

	var result *core.SolveResult
	switch cfg.Algorithm{
	case core.AlgoUCS:
		result = SolveUCS(board)
	case core.AlgoGBFS:
		result = SolveGBFS(board, heuristic)
	case core.AlgoAStar:
		result = SolveAStar(board, heuristic)
	case core.AlgoIDAStar:
		result = SolveIDAStar(board, heuristic)
	default:
		result = SolveAStar(board, heuristic)
	}

	result.ElapsedMs = time.Since(start).Milliseconds()
	return result
}