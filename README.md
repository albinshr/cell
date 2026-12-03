# cell

*Cellular automata in your terminal.*

![cell running Conway's Game of Life, rule 30, and rule 110 seeded at the right edge](assets/cell-demo.gif)

`cell` turns simple rules into moving patterns. Run a random elementary automaton, pick any Wolfram rule from 0-255, or watch Conway's Game of Life. It draws with Braille dots, follows your terminal when it resizes, and speeds up as the pattern grows.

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

### Release binaries

Download the latest archive for your operating system from [GitHub Releases](https://github.com/albinshr/cell/releases), extract it, and move `cell` somewhere in your `PATH`.

To verify a download against its build provenance:

```sh
gh attestation verify <archive> --repo albinshr/cell
```

### From source

```sh
git clone https://github.com/albinshr/cell.git
cd cell
go install .
```

## Usage

```
cell [life | [0-255] [left|center|right]]
```

| Command          | What it runs                              |
| ---------------- | ----------------------------------------- |
| `cell`           | A random elementary rule from 0-255       |
| `cell 30`        | Wolfram elementary rule 30                |
| `cell 90`        | Rule 90, with its sharp fractal triangles |
| `cell 110`       | Rule 110, dense and unpredictable         |
| `cell right`     | A random rule seeded at the right edge    |
| `cell 30 right`  | Rule 30 seeded at the right edge          |
| `cell 110 left`  | Rule 110 seeded at the left edge          |
| `cell life`      | Conway's Game of Life                     |
| `cell --help`    | Usage                                     |
| `cell --version` | Version                                   |

Elementary rules take an optional position, `left`, `center`, or `right`, which sets where the single starting cell goes. It defaults to `center`. Leave out the rule number to get a random rule. `cell life` takes no position.

## Controls

Press `q` or `Ctrl-C` to quit.

## Why?

It looks cool and I was bored

## License

[MIT](LICENSE)
