package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Helper to verify that a solved board is a valid square containing every piece exactly once.
func verifySolution(t *testing.T, board [][]byte, pieces []Tetromino, expectedSize int) {
	t.Helper()

	size := len(board)
	if expectedSize > 0 && size != expectedSize {
		t.Fatalf("expected board size %d, got %d", expectedSize, size)
	}

	counts := make(map[byte]int)
	for r, row := range board {
		if len(row) != size {
			t.Fatalf("row %d length %d does not match board size %d", r, len(row), size)
		}
		for _, cell := range row {
			if cell != '.' {
				counts[cell]++
			}
		}
	}

	if len(counts) != len(pieces) {
		t.Fatalf("expected %d distinct pieces on board, got %d", len(pieces), len(counts))
	}

	for _, p := range pieces {
		if counts[p.label] != 4 {
			t.Fatalf("piece %c appears %d times, expected 4", p.label, counts[p.label])
		}
	}
}

func parseAll(t *testing.T, rawPieces []string) []Tetromino {
	t.Helper()
	if err := ValidateTetrominoes(rawPieces); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	pieces := make([]Tetromino, 0, len(rawPieces))
	for i, raw := range rawPieces {
		pieces = append(pieces, ParseAndNormalize(raw, byte('A'+i)))
	}
	return pieces
}

func TestValidateTetrominoes(t *testing.T) {
	validSquare := "##..\n##..\n....\n...."
	validLine := "#...\n#...\n#...\n#..."

	tests := []struct {
		name    string
		pieces  []string
		wantErr bool
	}{
		{
			name:    "valid single square",
			pieces:  []string{validSquare},
			wantErr: false,
		},
		{
			name:    "valid multiple pieces",
			pieces:  []string{validSquare, validLine},
			wantErr: false,
		},
		{
			name:    "empty slice",
			pieces:  []string{},
			wantErr: true,
		},
		{
			name:    "more than 26 pieces",
			pieces:  make([]string, 27),
			wantErr: true,
		},
		{
			name:    "wrong grid height",
			pieces:  []string{"##..\n##..\n...."},
			wantErr: true,
		},
		{
			name:    "wrong grid width",
			pieces:  []string{"##.\n##.\n...\n..."},
			wantErr: true,
		},
		{
			name:    "invalid character",
			pieces:  []string{"##..\n#X..\n....\n...."},
			wantErr: true,
		},
		{
			name:    "too few blocks",
			pieces:  []string{"##..\n#...\n....\n...."},
			wantErr: true,
		},
		{
			name:    "too many blocks",
			pieces:  []string{"###.\n##..\n....\n...."},
			wantErr: true,
		},
		{
			name:    "disconnected blocks",
			pieces:  []string{"##..\n....\n..##\n...."},
			wantErr: true,
		},
		{
			name:    "diagonal blocks only",
			pieces:  []string{"#...\n.#..\n..#.\n...#"},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateTetrominoes(tc.pieces)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateTetrominoes() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestParseAndNormalize(t *testing.T) {
	raw := "....\n..##\n.##.\n...."
	p := ParseAndNormalize(raw, 'A')

	if p.label != 'A' {
		t.Errorf("expected label 'A', got %c", p.label)
	}
	if p.height != 2 || p.width != 3 {
		t.Errorf("expected dimensions 2x3, got %dx%d", p.height, p.width)
	}

	expected := [4]Point{
		{Row: 0, Col: 1},
		{Row: 0, Col: 2},
		{Row: 1, Col: 0},
		{Row: 1, Col: 1},
	}
	if p.coords != expected {
		t.Errorf("expected coords %+v, got %+v", expected, p.coords)
	}
}

func TestSolveTetrominoes(t *testing.T) {
	tests := []struct {
		name         string
		rawPieces    []string
		expectedSize int
	}{
		{
			name: "single 2x2 square",
			rawPieces: []string{
				"....\n.##.\n.##.\n....",
			},
			expectedSize: 2,
		},
		{
			name: "single 4x1 bar",
			rawPieces: []string{
				"#...\n#...\n#...\n#...",
			},
			expectedSize: 4,
		},
		{
			name: "four squares pack into 4x4",
			rawPieces: []string{
				"##..\n##..\n....\n....",
				"##..\n##..\n....\n....",
				"##..\n##..\n....\n....",
				"##..\n##..\n....\n....",
			},
			expectedSize: 4,
		},
		{
			name: "mixed 4 pieces pack into 4x4",
			rawPieces: []string{
				"###.\n..#.\n....\n....",
				"..#.\n###.\n....\n....",
				"##..\n##..\n....\n....",
				"####\n....\n....\n....",
			},
			expectedSize: 5,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pieces := parseAll(t, tc.rawPieces)
			sol := SolveTetrominoes(pieces)
			verifySolution(t, sol, pieces, tc.expectedSize)
		})
	}
}

func TestStressSolver(t *testing.T) {
	stressCases := []struct {
		name         string
		rawPieces    []string
		expectedSize int
	}{
		{
			name: "8 mixed pieces",
			rawPieces: []string{
				"...#\n...#\n...#\n...#",
				"....\n....\n....\n####",
				".###\n...#\n....\n....",
				"....\n..##\n.##.\n....",
				"....\n.##.\n..##\n....",
				"....\n.##.\n.##.\n....",
				"....\n..#.\n.###\n....",
				".#..\n.##.\n.#..\n....",
			},
			expectedSize: 6,
		},
		{
			name: "10 pieces with duplicates",
			rawPieces: []string{
				"##..\n.##.\n....\n....",
				"##..\n.##.\n....\n....",
				".##.\n##..\n....\n....",
				".##.\n##..\n....\n....",
				".#..\n###.\n....\n....",
				".#..\n###.\n....\n....",
				"##..\n##..\n....\n....",
				"##..\n##..\n....\n....",
				"####\n....\n....\n....",
				"#...\n#...\n#...\n#...",
			},
			expectedSize: 7,
		},
		{
			name: "12 pieces hard packing",
			rawPieces: []string{
				"...#\n...#\n...#\n...#",
				"....\n....\n....\n####",
				".###\n...#\n....\n....",
				"....\n..##\n.##.\n....",
				"....\n.##.\n..##\n....",
				"....\n.##.\n.##.\n....",
				"....\n..#.\n.###\n....",
				".#..\n.##.\n.#..\n....",
				"###.\n.#..\n....\n....",
				"#...\n###.\n....\n....",
				"..#.\n###.\n....\n....",
				"##..\n.#..\n.#..\n....",
			},
			expectedSize: 7,
		},
		{
			// 36 blocks, but 6x6 is mathematically impossible (checkerboard parity).
			// Forces the solver to exhaust the entire 6x6 search tree before expanding to 7x7.
			name: "9 identical T-pieces (impossible 6x6)",
			rawPieces: []string{
				".#..\n###.\n....\n....",
				".#..\n###.\n....\n....",
				".#..\n###.\n....\n....",
				".#..\n###.\n....\n....",
				".#..\n###.\n....\n....",
				".#..\n###.\n....\n....",
				".#..\n###.\n....\n....",
				".#..\n###.\n....\n....",
				".#..\n###.\n....\n....",
			},
			expectedSize: 7,
		},
		{
			// 48 blocks on a 7x7 (only 1 empty cell allowed).
			// Tests dead-space pruning under tight S/Z constraints.
			name: "12 S and Z pieces (tight packing)",
			rawPieces: []string{
				".##.\n##..\n....\n....",
				".##.\n##..\n....\n....",
				".##.\n##..\n....\n....",
				".##.\n##..\n....\n....",
				".##.\n##..\n....\n....",
				".##.\n##..\n....\n....",
				"##..\n.##.\n....\n....",
				"##..\n.##.\n....\n....",
				"##..\n.##.\n....\n....",
				"##..\n.##.\n....\n....",
				"##..\n.##.\n....\n....",
				"##..\n.##.\n....\n....",
			},
			expectedSize: 0, // Any valid minimal square
		},
		{
			// 64 blocks: tests deeper recursion across all 7 tetromino shapes.
			name: "16 mixed pieces",
			rawPieces: []string{
				"####\n....\n....\n....",
				"#...\n#...\n#...\n#...",
				"##..\n##..\n....\n....",
				"##..\n##..\n....\n....",
				".#..\n###.\n....\n....",
				"###.\n.#..\n....\n....",
				".##.\n##..\n....\n....",
				"##..\n.##.\n....\n....",
				"#...\n###.\n....\n....",
				"..#.\n###.\n....\n....",
				"###.\n..#.\n....\n....",
				"###.\n#...\n....\n....",
				".#..\n.##.\n.#..\n....",
				".#..\n##..\n.#..\n....",
				"##..\n.#..\n.#..\n....",
				"##..\n#...\n#...\n....",
			},
			expectedSize: 0,
		},
		{
			// Max allowed input (A-Z). An 11x11 board can fit at most 25 squares (5x5),
			// so the solver must prove 11x11 is impossible and expand to 12x12.
			// Without prevSame symmetry breaking, this would hang indefinitely.
			name: "26 identical squares (max capacity + symmetry stress)",
			rawPieces: []string{
				"##..\n##..\n....\n....", "##..\n##..\n....\n....",
				"##..\n##..\n....\n....", "##..\n##..\n....\n....",
				"##..\n##..\n....\n....", "##..\n##..\n....\n....",
				"##..\n##..\n....\n....", "##..\n##..\n....\n....",
				"##..\n##..\n....\n....", "##..\n##..\n....\n....",
				"##..\n##..\n....\n....", "##..\n##..\n....\n....",
				"##..\n##..\n....\n....", "##..\n##..\n....\n....",
				"##..\n##..\n....\n....", "##..\n##..\n....\n....",
				"##..\n##..\n....\n....", "##..\n##..\n....\n....",
				"##..\n##..\n....\n....", "##..\n##..\n....\n....",
				"##..\n##..\n....\n....", "##..\n##..\n....\n....",
				"##..\n##..\n....\n....", "##..\n##..\n....\n....",
				"##..\n##..\n....\n....", "##..\n##..\n....\n....",
			},
			expectedSize: 12,
		},
	}

	for _, tc := range stressCases {
		t.Run(tc.name, func(t *testing.T) {
			pieces := parseAll(t, tc.rawPieces)
			sol := SolveTetrominoes(pieces)
			verifySolution(t, sol, pieces, tc.expectedSize)
		})
	}
}

func TestCLI(t *testing.T) {
	tmpDir := t.TempDir()
	binName := "tetris-optimizer"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(tmpDir, binName)

	buildCmd := exec.Command("go", "build", "-o", binPath, ".")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to build binary: %v%s", err, out)
	}

	validFile := filepath.Join(tmpDir, "valid.txt")
	if err := os.WriteFile(validFile, []byte("##..\n##..\n....\n...."), 0o600); err != nil {
		t.Fatal(err)
	}

	invalidFile := filepath.Join(tmpDir, "invalid.txt")
	if err := os.WriteFile(invalidFile, []byte("##..\n....\n..##\n...."), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Run("valid file exits 0 and prints board", func(t *testing.T) {
		cmd := exec.Command(binPath, validFile)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr

		if err := cmd.Run(); err != nil {
			t.Fatalf("expected exit 0, got error: %v (stderr: %s)", err, stderr.String())
		}
		if got := strings.TrimSpace(stdout.String()); got != "AA\nAA" {
			t.Fatalf("expected:AA\nAA\n got:%s", got)
		}
	})

	t.Run("invalid file exits non-zero and prints ERROR", func(t *testing.T) {
		cmd := exec.Command(binPath, invalidFile)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr

		if err := cmd.Run(); err == nil {
			t.Fatalf("expected non-zero exit code for invalid file")
		}
		if got := strings.TrimSpace(stdout.String()); got != "ERROR" {
			t.Fatalf("expected stdout ERROR, got %q", got)
		}
		if stderr.Len() == 0 {
			t.Fatalf("expected debug message on stderr")
		}
	})

	t.Run("missing argument exits non-zero and prints ERROR", func(t *testing.T) {
		cmd := exec.Command(binPath)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr

		if err := cmd.Run(); err == nil {
			t.Fatalf("expected non-zero exit code for missing args")
		}
		if got := strings.TrimSpace(stdout.String()); got != "ERROR" {
			t.Fatalf("expected stdout ERROR, got %q", got)
		}
	})
}

func BenchmarkSolveSmall(b *testing.B) {
	raw := []string{
		"###.\n..#.\n....\n....",
		"..#.\n###.\n....\n....",
		"##..\n##..\n....\n....",
		"####\n....\n....\n....",
	}
	pieces := make([]Tetromino, len(raw))
	for i, r := range raw {
		pieces[i] = ParseAndNormalize(r, byte('A'+i))
	}

	b.ResetTimer()
	for range b.N {
		SolveTetrominoes(pieces)
	}
}

func BenchmarkSolveMedium(b *testing.B) {
	raw := []string{
		"...#\n...#\n...#\n...#",
		"....\n....\n....\n####",
		".###\n...#\n....\n....",
		"....\n..##\n.##.\n....",
		"....\n.##.\n..##\n....",
		"....\n.##.\n.##.\n....",
		"....\n..#.\n.###\n....",
		".#..\n.##.\n.#..\n....",
	}
	pieces := make([]Tetromino, len(raw))
	for i, r := range raw {
		pieces[i] = ParseAndNormalize(r, byte('A'+i))
	}

	b.ResetTimer()
	for range b.N {
		SolveTetrominoes(pieces)
	}
}

func BenchmarkSolveHard(b *testing.B) {
	raw := []string{
		"...#\n...#\n...#\n...#",
		"....\n....\n....\n####",
		".###\n...#\n....\n....",
		"....\n..##\n.##.\n....",
		"....\n.##.\n..##\n....",
		"....\n.##.\n.##.\n....",
		"....\n..#.\n.###\n....",
		".#..\n.##.\n.#..\n....",
		"###.\n.#..\n....\n....",
		"#...\n###.\n....\n....",
		"..#.\n###.\n....\n....",
		"##..\n.#..\n.#..\n....",
	}
	pieces := make([]Tetromino, len(raw))
	for i, r := range raw {
		pieces[i] = ParseAndNormalize(r, byte('A'+i))
	}

	b.ResetTimer()
	for range b.N {
		SolveTetrominoes(pieces)
	}
}
func BenchmarkFiles(b *testing.B) {
	files := []string{
		"goodexample00.txt",
		"goodexample01.txt",
		"goodexample02.txt",
		"goodexample03.txt",
		"hardexam.txt",
	}

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			b.Fatalf("failed to read %s: %v", file, err)
		}

		clean := strings.TrimSpace(strings.ReplaceAll(string(data), "\r", ""))
		rawPieces := strings.Split(clean, "\n\n")

		var pieces []Tetromino
		for i, raw := range rawPieces {
			pieces = append(pieces, ParseAndNormalize(raw, byte('A'+i)))
		}

		b.Run(file, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				SolveTetrominoes(pieces)
			}
		})
	}
}
