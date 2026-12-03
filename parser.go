package main

import "strings"

func ParseAndNormalize(raw string, label byte) Tetromino {
	var (
		pts   []Point
		piece Tetromino
	)
	minC, minR := 4, 4
	maxC, maxR := -1, -1
	lines := strings.Split(raw, "\n")

	for r := range 4 {
		for c := range 4 {
			if lines[r][c] == '#' {
				pts = append(pts, Point{Row: r, Col: c})
				if minR > r {
					minR = r
				}
				if minC > c {
					minC = c
				}
				if maxR < r {
					maxR = r
				}
				if maxC < c {
					maxC = c
				}
			}
		}
	}

	piece.label = label
	piece.height = maxR - minR + 1
	piece.width = maxC - minC + 1
	for i := range 4 {
		piece.coords[i].Row = pts[i].Row - minR
		piece.coords[i].Col = pts[i].Col - minC
	}
	return piece
}
