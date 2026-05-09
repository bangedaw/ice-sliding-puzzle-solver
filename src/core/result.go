package core

type SolutionStep struct{
	Move byte
	StateBefore State
	StateAfter State
	Path []Point
	MoveCost int
}

type SolveResult struct{
	Found bool
	Steps []SolutionStep
	TotalCost int
	Iterations int
	ElapsedMs int64
}

func (r *SolveResult) MovesString() string{
	if len(r.Steps) == 0{
		return ""
	}
	b := make([]byte, len(r.Steps))
	for i, s := range r.Steps{
		b[i] = s.Move
	}
	return string(b)
}