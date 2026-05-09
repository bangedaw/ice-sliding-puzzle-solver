package core

type SlideResult struct{
	LandPos Point
	TilesCrossed []Point
	MoveCost int
	NewNextCheckpoint int8
	HitLava bool
	FellOff bool
	OutOfOrder bool
}

func (r SlideResult) IsGameOver() bool{
	return r.HitLava || r.FellOff || r.OutOfOrder
}

func (r SlideResult) IsNoMove(startPos Point) bool{
	return !r.IsGameOver() && r.LandPos == startPos
}

func Slide(board *Board, state State, dir Direction) SlideResult{
	delta := DirDeltas[dir]
	result := SlideResult{
		LandPos: state.Pos,
		NewNextCheckpoint: state.NextCheckpoint,
	}

	cur := state.Pos
	nextCP := int(state.NextCheckpoint)
	numCount := board.NumberCount

	for {
		nr := cur.Row + delta.Row
		nc := cur.Col + delta.Col

		if nr < 0 || nr >= board.Rows || nc < 0 || nc >= board.Cols{
			result.FellOff = true
			return result
		}

		cell := board.Cells[nr][nc]

		if cell.Type == CellWall{
			result.LandPos = cur
			result.NewNextCheckpoint = int8(nextCP)
			return result
		}

		cur = Point{nr, nc}
		result.TilesCrossed = append(result.TilesCrossed, cur)
		result.MoveCost += board.Cost[nr][nc]

		if cell.Type == CellLava{
			result.HitLava = true
			return result
		}

		if cell.Type == CellNumber{
			num := int(cell.Number)
			switch{
			case nextCP >= numCount:
			case num < nextCP:
			case num == nextCP:
				nextCP++
			default:
				result.OutOfOrder = true
				return result
			}
		}
	}
}