# Contributing

Thanks for wanting to help. Small PRs are welcome, and so are new automata.

## Build and test

You need Go (see `go.mod` for the version).

```sh
git clone https://github.com/albinshr/cell.git
cd cell
go build .
go test ./...
./cell 30
```

## Where things live

- `main.go` parses arguments and picks the automaton.
- `elementary/` runs Wolfram elementary rules 0-255.
- `life/` runs Conway's Game of Life.
- `ui/` draws to the terminal with Braille characters and handles keys.

To add a new automaton, make a package with a type that implements `ui.Grid` (`Width`, `Height`, `Resize`, `Alive`, `Step`), wire it up in `main.go`, and add tests. The `life` package is a good small example.

## Picking something to work on

Issues labeled [good first issue](https://github.com/albinshr/cell/labels/good%20first%20issue) are a good place to start. Comment on the issue so nobody else picks the same one. For bigger ideas, open an issue or a discussion first.

## Pull requests

- Keep each PR to one change.
- Run `gofmt` and `go test ./...` before pushing.
- If you add a command or key, update `--help` and the README.
