package main

import (
	"fmt"
	"strings"
)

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

// hasValidPieceCount checks that the number of pieces is between 1 and 26 [A-Z].
func hasValidPieceCount(rawPieces []string) bool {
	return len(rawPieces) <= 26 && len(rawPieces) > 0
}

// hasValidGrid verifies that the piece has exactly 4 lines of 4 valid characters.
func hasValidGrid(raw string) bool {
	lines := strings.Split(raw, "\n")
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

// countBlocks returns the number of '#' cells in the piece string.
func countBlocks(raw string) int {
	return strings.Count(raw, "#")
}

// isConnected verifies all '#' blocks form a single contiguous tetromino using flood fill.
func isConnected(raw string) bool {
	lines := strings.Split(raw, "\n")
	var visited [4][4]bool
	startRow, startCol := -1, -1

findStart:
	for r := range 4 {
		for c := range 4 {
			if lines[r][c] == '#' {
				startRow, startCol = r, c
				break findStart
			}
		}
	}
	return countConnected(lines, &visited, startRow, startCol) == 4
}

// countConnected returns the number of contiguous '#' cells reachable from (r, c) using DFS.
func countConnected(lines []string, visited *[4][4]bool, r, c int) int {
	if r < 0 || r >= 4 || c < 0 || c >= 4 || visited[r][c] || lines[r][c] != '#' {
		return 0
	}

	visited[r][c] = true

	count := 1
	count += countConnected(lines, visited, r-1, c) // Up
	count += countConnected(lines, visited, r+1, c) // Down
	count += countConnected(lines, visited, r, c+1) // Right
	count += countConnected(lines, visited, r, c-1) // Left

	return count
}
