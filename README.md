# Advent of Code 2026

## Usage

```bash
go run ./cmd/newday 5   # creates day05/ (main.go, main_test.go, example.txt, input.txt)
go test ./day05
go run ./day05 1                    # part 1 on day05/input.txt
go run ./day05 2 day05/example.txt # part 2 on another file
```

Paste the example from the puzzle into `example.txt` and your puzzle input into `input.txt` (gitignored). Set the expected values in `main_test.go`; the real-input test skips while `input.txt` is empty.
