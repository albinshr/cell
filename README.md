# cell

*Cellular automata in your terminal.*

![cell running rule 30 and Conway's Game of Life](assets/cell-demo.gif)

`cell` turns simple rules into moving patterns. Run a random elementary automaton, choose any Wolfram rule from 0-255, or watch Conway's Game of Life. It draws with Braille dots, resizes with your terminal, and accelerates as the pattern develops.

## Installation

### Homebrew

```sh
brew install albinshr/tap/cell
```

### Go

```sh
go install github.com/albinshr/cell@latest
```

## Commands

| Command | What it runs |
| --- | --- |
| `cell` | A random elementary rule from 0-255 |
| `cell 30` | Wolfram elementary rule 30 |
| `cell 90` | Rule 90, with its sharp fractal triangles |
| `cell 110` | Rule 110, dense and unpredictable |
| `cell life` | Conway's Game of Life |
| `cell --help` | Usage |
| `cell --version` | Version |

### Release binaries

Download the latest archive for your operating system from [GitHub Releases](https://github.com/albinshr/cell/releases), extract it, and move `cell` somewhere in your `PATH`.

### From source

```sh
git clone https://github.com/albinshr/cell.git
cd cell
go install .
```

## Why?

It looks cool and I was bored
