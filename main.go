package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

type Point struct {
	X int
	Y int
}
type Tetromino struct {
	coords [4]Point
	label  rune
}

func main() {
	var pieces []Tetromino
	if len(os.Args) != 2 {
		log.Fatal("usage: go run main.go <filename>")
	}

	fileBytes, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}

	cleanInput := strings.ReplaceAll(string(fileBytes), "\r", "")
	cleanInput = strings.TrimSpace(cleanInput)
	rawPieces := strings.Split(cleanInput, "\n\n")

	if err := ValidateTetrominoes(rawPieces); err != nil {
		log.Fatalf("invalid input: %v", err)
	}
	for i := 0; i < len(rawPieces); i++ {
		pieces = append(pieces, ParseAndNormalize(rawPieces[i], rune('A'+i)))
	}
	sol := SolveTetrominoes(pieces)
	for i := 0; i < len(sol); i++ {
		for j := 0; j < len(sol[i]); j++ {
			fmt.Print(string(sol[i][j]), " ")
		}
		fmt.Println()
	}
}

func ValidateTetrominoes(rawPieces []string) error {
	if !hasValidPieceCount(rawPieces) {
		return fmt.Errorf("invalid number of tetrominoes: must be between 1 and 26")
	}
	for i, raw := range rawPieces {
		pieceNum := i + 1

		if !hasValidGrid(raw) {
			return fmt.Errorf("tetromino #%d must be a 4x4 grid of '.' and '#'", pieceNum)
		}
		if blockCount := countBlocks(raw); blockCount != 4 {
			return fmt.Errorf("tetromino #%d has %d blocks, expected 4", pieceNum, blockCount)
		}

		if !isConnected(raw) {
			return fmt.Errorf("tetromino #%d blocks are not connected", pieceNum)
		}
	}
	return nil
}

// hasValidGrid verifies that the piece has exactly 4 lines of 4 valid characters.
func hasValidGrid(raw string) bool {
	lines := strings.Split(strings.TrimSpace(raw), "\n")
	if len(lines) != 4 {
		return false
	}

	for _, line := range lines {
		if len(line) != 4 {
			return false
		}
		for _, ch := range line {
			if ch != '#' && ch != '.' {
				return false
			}
		}
	}
	return true
}
func hasValidPieceCount(rawPieces []string) bool {
	return len(rawPieces) <= 26 && len(rawPieces) > 0
}

// countBlocks returns the number of '#' cells in the piece string.
func countBlocks(raw string) int {
	return strings.Count(raw, "#")
}

// isConnected verifies all '#' blocks form a single contiguous tetromino using flood fill.
func isConnected(raw string) bool {
	lines := strings.Split(strings.TrimSpace(raw), "\n")
	startRow, startCol := -1, -1

findStart:
	for r := 0; r < len(lines); r++ {
		for c := 0; c < len(lines[r]); c++ {
			if lines[r][c] == '#' {
				startRow, startCol = r, c
				break findStart
			}
		}
	}
	return countConnected(lines, startRow, startCol) == 4
}

// countConnected explores adjacent '#' cells recursively and marks visited cells as '.'. DFS
func countConnected(lines []string, r, c int) int {
	if r < 0 || r >= len(lines) || c < 0 || c >= len(lines[r]) || lines[r][c] != '#' {
		return 0
	}

	// Mark cell as visited by modifying the line string
	temp := []byte(lines[r])
	temp[c] = '.'
	lines[r] = string(temp)

	visited := 1
	visited += countConnected(lines, r-1, c) // Up
	visited += countConnected(lines, r+1, c) // Down
	visited += countConnected(lines, r, c+1) // Right
	visited += countConnected(lines, r, c-1) // Left

	return visited
}

func ParseAndNormalize(raw string, label rune) Tetromino {
	var (
		pts   []Point
		piece Tetromino
	)
	minC, minR := 4, 4
	lines := strings.Split(strings.TrimSpace(raw), "\n")

	for r := 0; r < 4; r++ {
		for c := 0; c < 4; c++ {
			if lines[r][c] == '#' {
				pts = append(pts, Point{r, c})
				if minR > r {
					minR = r
				}
				if minC > c {
					minC = c
				}
			}
		}
	}
	piece.label = label
	for i := 0; i < 4; i++ {
		piece.coords[i].X = pts[i].X - minR
		piece.coords[i].Y = pts[i].Y - minC
	}
	return piece
}
func createBoard(size int) [][]rune {
	board := make([][]rune, size)
	for i := range board {
		board[i] = make([]rune, size)
		for j := range board[i] {
			board[i][j] = '.'
		}
	}
	return board
}
func setPiece(board [][]rune, piece Tetromino, r, c int, val rune) {
	for _, pt := range piece.coords {
		board[r+pt.X][c+pt.Y] = val
	}
}
func SolveTetrominoes(pieces []Tetromino) [][]rune {
	size := 2
	for size*size < len(pieces)*4 {
		size++
	}
	for {
		board := createBoard(size)
		if solve(board, pieces, 0) {
			return board
		}
		size++
	}
}
func solve(board [][]rune, pieces []Tetromino, index int) bool {
	if index == len(pieces) {
		return true
	}
	size := len(board)
	piece := pieces[index]

	for r := 0; r < size; r++ {
		for c := 0; c < size; c++ {
			if canPlace(board, piece, r, c) {
				setPiece(board, piece, r, c, piece.label)
				if solve(board, pieces, index+1) {
					return true
				}
				setPiece(board, piece, r, c, '.')
			}
		}
	}
	return false
}
func canPlace(board [][]rune, piece Tetromino, r, c int) bool {
	size := len(board)
	for _, pt := range piece.coords {
		newR := r + pt.X
		newC := c + pt.Y
		if newR < 0 || newR >= size || newC < 0 || newC >= size {
			return false
		}
		if board[newR][newC] != '.' {
			return false
		}
	}
	return true
}
