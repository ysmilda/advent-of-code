# Advent-of-code

These are my solutions for the [Advent of code](https://adventofcode.com/) puzzles.

Everything is available through a single CLI (`go run . --help`, or `make build` for a standalone `aoc` binary).

To generate the next day run:

```
go run . generate -y xxxx -d xx -s xxx
```

This creates the day from the templates, registers it in `days.go` (the same as `update`) and fetches the missing inputs (the same as `fetch`), so it is ready to run right away. The token can also be provided through the `AOC_SESSION` environment variable.

Puzzle inputs can be fetched with:

```
go run . fetch -s xxx
```

The token can also be provided through the `AOC_SESSION` environment variable. This fetches the input for all years and days defined in the `solutions` directory. If the input already exists it will not be fetched again. These inputs won't be commited to the repository as per the [Advent of code faq](https://adventofcode.com/about).

To include the new solution in the days.go file run:

```
go run . update
```

This updates the days.go file to include all solutions defined in the `solutions` directory.

To run the solutions:

```
go run . run -y xxxx -d xx
```

Setting the day to 0 (the default) runs all solutions for that year. Inputs are read from `input.txt` in each day's directory at runtime. When one is missing, `run` fetches it first (this needs the `-s` flag or `AOC_SESSION`). Tests and benchmarks that need the real input are skipped when `input.txt` is absent.
