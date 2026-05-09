package core

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type CellType uint8
const (
	CellPath CellType = iota
	CellWall
	CellLava
	CellStart
	CellGoal
	CellNumber
)

type Cell struct {
	Type CellType
	Number int8
}

type Board struct {
	Rows, Cols int
	Cells [][]Cell
	Cost [][]int
	StartPos Point
	GoalPos Point
	NumberCount int
	NumberPos [10]Point
}

func ParseBoard(filename string) (*Board, error){
	f, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("cannot open %q: %w", filename, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)

	nextLine := func() (string, bool){
		for scanner.Scan() {
			line := strings.TrimRight(scanner.Text(), "\r\n ")
			if line != "" {
				return line, true
			}
		}
		return "", false
	}

	line, ok := nextLine()
	if !ok {
		return nil, fmt.Errorf("file is empty")
	}
	parts := strings.Fields(line)
	if len(parts) < 2 {
		return nil, fmt.Errorf("first line must be 'N M', got %q", line)
	}
	n, e1 := strconv.Atoi(parts[0])
	m, e2 := strconv.Atoi(parts[1])
	if e1 != nil || e2 != nil || n <= 0 || m <= 0 {
		return nil, fmt.Errorf("invalid board dimensions %q", line)
	}

	board := &Board{
		Rows: n,
		Cols: m,
		Cells: make([][]Cell, n),
		Cost: make([][]int, n),
	}
	for i := range board.NumberPos{
		board.NumberPos[i] = Point{-1, -1}
	}
	for r := 0; r < n; r++{
		board.Cells[r] = make([]Cell, m)
		board.Cost[r] = make([]int, m)
	}

	hasStart, hasGoal := false, false
	maxNum := -1

	for r := 0; r < n; r++{
		line, ok = nextLine()
		if !ok{
			return nil, fmt.Errorf("unexpected EOF at board row %d", r)
		}
		runes := []rune(line)
		for c := 0; c < m; c++{
			var ch rune
			if c < len(runes){
				ch = runes[c]
			} else {
				ch = '*'
			}

			cell := Cell{Number: -1}
			switch ch {
			case '*':
				cell.Type = CellPath
			case 'X':
				cell.Type = CellWall
			case 'L':
				cell.Type = CellLava
			case 'Z':
				cell.Type = CellStart
				if hasStart{
					return nil, fmt.Errorf("duplicate start 'Z' at (%d,%d)", r, c)
				}
				board.StartPos = Point{r, c}
				hasStart = true
			case 'O':
				cell.Type = CellGoal
				if hasGoal{
					return nil, fmt.Errorf("duplicate goal '0' at (%d,%d)", r, c)
				}
				board.GoalPos = Point{r, c}
				hasGoal = true
			default:
				if ch >= '0' && ch <= '9'{
					num := int(ch - '0')
					if board.NumberPos[num].Row != -1{
						return nil, fmt.Errorf("duplicate checkpoint digit %d at (%d,%d)", num, r, c)
					}
					cell.Type = CellNumber
					cell.Number = int8(num)
					board.NumberPos[num] = Point{r, c}
					if num > maxNum {
						maxNum = num
					}
				} else {
					return nil, fmt.Errorf("unknown cell character %q at (%d,%d)", string(ch), r, c)
				}
			}
			board.Cells[r][c] = cell
		}
	}

	if !hasStart{
		return nil, fmt.Errorf("board has no start position 'Z'")
	}

	if !hasGoal {
		return nil, fmt.Errorf("board has no goal at position 'O'")
	}

	if maxNum >= 0{
		board.NumberCount = maxNum + 1
		for i := 0; i <= maxNum; i++{
			if board.NumberPos[i].Row == -1{
				return nil, fmt.Errorf("checkpoint sequence gap: digit %d is missing", i)
			}
		}
	}

	for r := 0; r < n; r++{
		line, ok = nextLine()
		if !ok {
			return nil, fmt.Errorf("unexpected EOF at cost row %d", r)
		}
		fields := strings.Fields(line)
		for c := 0; c < m; c++{
			if c >= len(fields){
				continue
			}
			v, err := strconv.Atoi(fields[c])
			if err != nil {
				return nil, fmt.Errorf("invalid cost %q at (%d,%d)", fields[c], r, c)
			}
			if v < 0 {
				return nil, fmt.Errorf("negative cost %d at (%d,%d)", v, r, c)
			}
			board.Cost[r][c] = v
		}
	}

	return board, nil
}

func (b *Board) InBound(p Point) bool {
	return p.Row >= 0 && p.Row < b.Rows && p.Col >= 0 && p.Col < b.Cols
}

func (b *Board) CellAt(p Point) Cell{
	if !b.InBound(p){
		return Cell{Type: CellWall, Number: -1}
	}
	return b.Cells[p.Row][p.Col]
}