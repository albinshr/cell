# cell

*Cellular automata in your terminal.*

`cell` is a small terminal tool for watching simple rules grow into complex patterns. Start it with no arguments and it picks a random elementary rule. Or choose one yourself.

```plaintext
cell
cell life
cell 30
```

- `cell` runs a random elementary rule from 0-255.
- `cell life` runs Conway's Game of Life.
- `cell 30` runs Wolfram elementary rule 30. Numbers 0-255 are valid.

## Installation

### Homebrew

```plaintext
brew install albinshr/tap/cell
```

### Go

```plaintext
go install github.com/albinshr/cell@latest
```

### Release binaries

Download the latest archive for your operating system from [GitHub Releases](https://github.com/albinshr/cell/releases), extract it, and move `cell` somewhere in your `PATH`.

### From source

```plaintext
git clone https://github.com/albinshr/cell.git
cd cell
go install .
```

## Usage

```plaintext
cell --help
cell --version
```

## Why?

It looks cool and I was bored
