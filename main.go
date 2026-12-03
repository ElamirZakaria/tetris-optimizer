package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("ERROR")
		fmt.Fprintln(os.Stderr, "usage: go run . <filename>")
		os.Exit(1)
	}

	fileBytes, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("ERROR")
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	content := strings.ReplaceAll(string(fileBytes), "\r\n", "\n")
	content = strings.TrimSuffix(content, "\n")
	if content == "" {
		fmt.Println("ERROR")
		fmt.Fprintln(os.Stderr, "empty input file")
		os.Exit(1)
	}

	rawPieces := strings.Split(content, "\n\n")
	if err := ValidateTetrominoes(rawPieces); err != nil {
		fmt.Println("ERROR")
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	pieces := make([]Tetromino, 0, len(rawPieces))
	for i, raw := range rawPieces {
		pieces = append(pieces, ParseAndNormalize(raw, byte('A'+i)))
	}

	sol := SolveTetrominoes(pieces)
	for _, row := range sol {
		fmt.Println(string(row))
	}
}
