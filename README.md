# cell

*Cellular automata in your terminal.*

`cell` is a small terminal tool for watching simple rules grow into complex patterns. Start it with no arguments and it picks a beautiful automaton. Or choose one yourself.

```plaintext
cell
cell life
cell 30
```

- `cell` runs a random automaton.
- `cell life` runs Conway's Game of Life.
- `cell 110` runs Wolfram elementary rule 30. Numbers 0-255 are valid.

## Installation

For local development, the target workflow is:

```plaintext
git clone https://github.com/albinshr/cell.git
cd cell
go run .
```

## Why?

It looks cool and I was bored
