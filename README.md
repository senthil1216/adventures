# Advent of Code

Go solutions for Advent of Code. Requires Go 1.27 or newer.

## Leaderboard

Use join code `5134308-3d999e7d` to join our Advent of Code private leaderboard.

## Run a solution

Run any day directly from the repository root:

```sh
go run ./2024/03
```

Each `main.go` reads the `input` file beside it, prints the answer for each
available part in order, and verifies recorded answers with `aoc.Check`.

## Work in VS Code

This repository includes workspace settings in `.vscode/` for the official
**Go** extension (`golang.go`) with `gopls`, `staticcheck`, and Delve (`dlv`):

- Open any `YEAR/DD/main.go` and press **Cmd+Shift+B** (**Go: Run Current Day**)
  to run it in the terminal panel.
- Set a breakpoint in any `YEAR/DD/main.go` and press **F5** (**Debug Current Day**)
  to step through the solution.
- To try a sample input, call `part1` or `part2` directly in `main()` with sample
  text and check it with `aoc.Check`:

```go
sample := "mul(2,3)"
aoc.Check(part1(sample), 6)
```

## Start a puzzle

Create `YEAR/DD/main.go` and save the puzzle input beside it as `YEAR/DD/input`.
Copy the layout from an existing day, write `part1(text)` and `part2(text)` as
you solve them, and record the expected answers in `main()` with `aoc.Check`.

## Solutions

| Year | Days |
| --- | --- |
| 2020 | [01](2020/01/main.go), [02](2020/02/main.go), [03](2020/03/main.go), [04](2020/04/main.go), [05](2020/05/main.go), [06](2020/06/main.go), [07](2020/07/main.go), [08](2020/08/main.go), [09](2020/09/main.go), [10](2020/10/main.go), [11](2020/11/main.go) |
| 2021 | [01](2021/01/main.go), [02](2021/02/main.go), [03](2021/03/main.go), [04](2021/04/main.go), [05](2021/05/main.go), [06](2021/06/main.go), [07](2021/07/main.go), [08](2021/08/main.go), [09](2021/09/main.go), [10](2021/10/main.go), [11](2021/11/main.go), [12](2021/12/main.go), [13](2021/13/main.go), [14](2021/14/main.go) |
| 2022 | [01](2022/01/main.go), [02](2022/02/main.go), [03](2022/03/main.go), [04](2022/04/main.go), [05](2022/05/main.go), [06](2022/06/main.go), [07](2022/07/main.go), [08](2022/08/main.go), [09](2022/09/main.go), [10](2022/10/main.go), [11](2022/11/main.go), [12](2022/12/main.go), [13](2022/13/main.go), [14](2022/14/main.go), [15](2022/15/main.go), [17](2022/17/main.go), [18](2022/18/main.go) |
| 2023 | [01](2023/01/main.go) |
| 2024 | [01](2024/01/main.go), [02](2024/02/main.go), [03](2024/03/main.go) |
| 2025 | [Day 1 · Secret Entrance](2025/01/main.go), [Day 2 · Gift Shop](2025/02/main.go) |
