# Tetris Optimizer

A Go command-line tool that reads a list of tetrominoes from a file and assembles them into the smallest possible square using backtracking with pruning.

## Project Structure

```text
.
├── main.go       # CLI entry point, file I/O, and error reporting
├── types.go      # Point and Tetromino data structures
├── validator.go  # Input format, block count, and connectivity validation
├── parser.go     # Coordinate extraction and top-left normalization
├── solver.go     # Backtracking solver with symmetry breaking and dead-space pruning
├── main_test.go  # Unit tests, stress tests, CLI tests, and benchmarks
└── README.md
```

## How It Works

1. **Validation (`validator.go`):** Ensures there are between 1 and 26 pieces, each piece is a 4×4 grid of `.` and `#`, has exactly 4 `#` blocks, and forms a single connected shape (verified via DFS flood fill using a stack-allocated `[4][4]bool` array).
2. **Normalization (`parser.go`):** Shifts each tetromino's coordinates to `(0, 0)` and computes its bounding `height` and `width`, labeling pieces sequentially from `A` to `Z`.
3. **Solving (`solver.go`):** Starts with the minimum possible square size (`ceil(sqrt(n * 4))`, or the largest piece dimension) and expands the board only if no valid packing exists. Two optimizations keep the search fast:
   * **Symmetry breaking (`prevSame`):** Identical pieces are forced to be placed in order, avoiding duplicate search branches.
   * **Dead-space pruning (`hasTooMuchDeadSpace`):** Detects isolated empty pockets smaller than 4 cells (which can never hold a tetromino) and backtracks early if dead cells exceed the board's empty-cell budget.

## Usage

```bash
go run . <path-to-input-file>
```

### Example Input (`sample.txt`)

```text
...#
...#
...#
...#

....
....
..##
..##
```

### Example Output

```text
ABBA
ABBA
A...
A...
```

If the input file is invalid or cannot be read, the program prints `ERROR` to `stdout`, writes the underlying reason to `stderr`, and exits with status code `1`.

## Testing & Benchmarks

Run all unit, stress, and CLI tests:

```bash
go test -v ./...
```

Run benchmarks with memory allocation stats:

```bash
go test -bench=. -benchmem ./...
```
