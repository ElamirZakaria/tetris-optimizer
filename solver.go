package main

type Solver struct {
	board     [][]byte
	visited   [][]bool
	pieces    []Tetromino
	prevSame  []int
	placedPos []int
	maxEmpty  int
}

func SolveTetrominoes(pieces []Tetromino) [][]byte {
	size := 2
	for size*size < len(pieces)*4 {
		size++
	}

	prevSame := make([]int, len(pieces))
	for i, p := range pieces {
		if p.width > size {
			size = p.width
		}
		if p.height > size {
			size = p.height
		}
		prevSame[i] = -1
		for j := i - 1; j >= 0; j-- {
			if pieces[j].coords == p.coords {
				prevSame[i] = j
				break
			}
		}
	}

	placedPos := make([]int, len(pieces))
	for {
		s := newSolver(size, pieces, prevSame, placedPos)
		if s.solve(0) {
			return s.board
		}
		size++
	}
}

func newSolver(size int, pieces []Tetromino, prevSame, placedPos []int) *Solver {
	visited := make([][]bool, size)
	for i := range visited {
		visited[i] = make([]bool, size)
	}
	return &Solver{
		board:     createBoard(size),
		visited:   visited,
		pieces:    pieces,
		prevSame:  prevSame,
		placedPos: placedPos,
		maxEmpty:  size*size - len(pieces)*4,
	}
}

func (s *Solver) solve(index int) bool {
	if index == len(s.pieces) {
		return true
	}

	size := len(s.board)
	piece := s.pieces[index]
	startPos := 0
	if prev := s.prevSame[index]; prev != -1 {
		startPos = s.placedPos[prev] + 1
	}

	startR := startPos / size
	startC := startPos % size

	maxR := size - piece.height
	maxC := size - piece.width

	for r := startR; r <= maxR; r++ {
		cStart := 0
		if r == startR {
			cStart = startC
		}
		for c := cStart; c <= maxC; c++ {
			if s.canPlace(piece, r, c) {
				s.setPiece(piece, r, c, piece.label)
				s.placedPos[index] = r*size + c

				if !s.hasTooMuchDeadSpace() && s.solve(index+1) {
					return true
				}
				s.setPiece(piece, r, c, '.')
			}
		}
	}
	return false
}

func createBoard(size int) [][]byte {
	board := make([][]byte, size)
	for i := range board {
		board[i] = make([]byte, size)
		for j := range board[i] {
			board[i][j] = '.'
		}
	}
	return board
}

func (s *Solver) canPlace(piece Tetromino, r, c int) bool {
	for _, pt := range piece.coords {
		if s.board[r+pt.Row][c+pt.Col] != '.' {
			return false
		}
	}
	return true
}

func (s *Solver) setPiece(piece Tetromino, r, c int, val byte) {
	for _, pt := range piece.coords {
		s.board[r+pt.Row][c+pt.Col] = val
	}
}

func (s *Solver) hasTooMuchDeadSpace() bool {
	size := len(s.board)
	for i := range s.visited {
		clear(s.visited[i])
	}

	deadCells := 0
	for r := range size {
		for c := range size {
			if s.board[r][c] == '.' && !s.visited[r][c] {
				pocketSize := s.countEmptyPocket(r, c)
				if pocketSize < 4 {
					deadCells += pocketSize
					if deadCells > s.maxEmpty {
						return true
					}
				}
			}
		}
	}
	return false
}

func (s *Solver) countEmptyPocket(r, c int) int {
	size := len(s.board)
	if r < 0 || r >= size || c < 0 || c >= size || s.visited[r][c] || s.board[r][c] != '.' {
		return 0
	}
	s.visited[r][c] = true
	return 1 +
		s.countEmptyPocket(r-1, c) +
		s.countEmptyPocket(r+1, c) +
		s.countEmptyPocket(r, c-1) +
		s.countEmptyPocket(r, c+1)
}
