package core

type Point struct{Row, Col int}

type Direction int

const (
	DirUp Direction = 0
	DirDown Direction = 1
	DirLeft Direction = 2
	DirRight Direction = 3
)

var DirDeltas = [4]Point{
	DirUp: {-1, 0},
	DirDown: {1, 0},
	DirLeft: {0, -1},
	DirRight: {0, 1},
}

var DirChars = [4]byte{
	DirUp: 'U',
	DirDown: 'D',
	DirLeft: 'L',
	DirRight: 'R',
}

var CharToDir = map[byte]Direction{
	'U' : DirUp,
	'D' : DirDown,
	'L' : DirLeft,
	'R' : DirRight,
}

var AllDirections = [4]Direction{DirUp, DirDown, DirLeft, DirRight}

type AlgorithmType int

const (
	AlgoUCS AlgorithmType = 0
	AlgoGBFS AlgorithmType = 1
	AlgoAStar AlgorithmType = 2
	AlgoIDAStar AlgorithmType = 3
)

func (a AlgorithmType) String() string {
	switch a {
	case AlgoUCS:
		return "UCS"
	case AlgoGBFS:
		return "GBFS"
	case AlgoAStar:
		return "A*"
	case AlgoIDAStar:
		return "IDA*"
	}
	return "Unknown"
}

type HeuristicType int 

const (
	HeuristicH1 HeuristicType = 0	
	HeuristicH2 HeuristicType = 1
	HeuristicH3 HeuristicType = 2
)

func (h HeuristicType) String() string {
	switch h {
	case HeuristicH1:
		return "H1 - Manhattan (next target)"
	case HeuristicH2:
		return "H2 - Checkpoint-chain (main)"
	case HeuristicH3:
		return "H3 - Euclidean (next target)"
	}
	return "Unknown"
}