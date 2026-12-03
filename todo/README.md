# To-do

self: Build slowly. Keep the first version small.

## MVP

- [ ] Initialize the Go module.

- [ ] Add CLI argument handling for `cell`, `cell life`, and `cell 0` through `cell 255`.
- [ ] Implement Conway's Game of Life.
- [ ] Implement Wolfram elementary cellular automata.
- [ ] Render cells in the terminal.
- [ ] Add pause and quit keys.

### Make it easier to install

- [ ] Publish a Go release binary.
- [ ] Add `go install github.com/albinshr/cell@latest` instructions.
- [ ] Add a Homebrew formula.
- [ ] Add release automation.

## Design reminders

- Do not add configuration before the core feels good.
- Do not add export formats before the terminal view looks good.
- Prefer one working feature over five half-finished features.
- The empty `cell` command should always do something beautiful.
