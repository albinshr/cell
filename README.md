# cell

[![prompts](https://howmanyprompts.dev/github/albinshr/cell.svg)](https://howmanyprompts.dev/github/albinshr/cell)

*Cellular automata in your terminal.*

<p align="center">
  <img src="assets/cell-demo.gif" alt="cell running Conway's Game of Life, rule 30, and rule 110 seeded at the right edge" width="52.5%">
  <img src="assets/cell30.gif" alt="cell running rule 30 full screen" width="45.5%">
</p>

`cell` turns simple rules into moving patterns. Run a random elementary automaton, pick any Wolfram rule from 0-255, or watch Conway's Game of Life and Brian's Brain. It draws with Braille dots, follows your terminal when it resizes, and speeds up as the pattern grows.

## Try

```plaintext
cell 30
```

## Install

### Homebrew

```sh
brew install albinshr/tap/cell
```

If macOS asks for a keychain password during install, click Deny. Homebrew is only looking for an optional GitHub login and the install still works.

### Install script

```sh
curl -fsSL https://raw.githubusercontent.com/albinshr/cell/main/install.sh | sh
```

Verifies the checksum and installs to `~/.local/bin`. Set `CELL_INSTALL_DIR` to install elsewhere.

### Go

```sh
go install github.com/albinshr/cell@latest
```

### From source

```sh
git clone https://github.com/albinshr/cell.git
cd cell
go install .
```

## Usage

```
cell [life | brain | [0-255] [left|center|right]]
```

| Command          | What it runs                        |
| ---------------- | ----------------------------------- |
| `cell`           | A random elementary rule from 0-255 |
| `cell 30`        | Wolfram elementary rule 30          |
| `cell 30 right`  | Rule 30 seeded at the right edge    |
| `cell 110 left`  | Rule 110 seeded at the left edge    |
| `cell life`      | Conway's Game of Life               |
| `cell brain`     | Brian's Brain                       |
| `cell --help`    | Usage                               |
| `cell --version` | Version                             |

Elementary rules take an optional position, `left`, `center`, or `right`, which sets where the single starting cell goes. It defaults to `center`. Leave out the rule number to get a random rule. `cell life` and `cell brain` take no position.

Brian’s Brain has three states: off, firing, and dying. Only firing cells are drawn. Off cells turn on when exactly two of their eight neighbors are firing; firing cells become dying, then turn off.

## Controls

- `r` — restart the simulation

Press `q` or `Ctrl-C` to quit.

Set `CELL_COLOR` to `black`, `red`, `green`, `yellow`, `blue`, `magenta`, `cyan`, or `white` to change the live-cell color. For example:

```sh
CELL_COLOR=cyan cell life
```

`NO_COLOR=1` still disables cell colors and takes precedence over `CELL_COLOR`.

## Why?

It looks cool and I was bored

## License

[MIT](LICENSE)
