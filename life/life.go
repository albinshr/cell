package life

import "math/rand/v2"

const (
	minimumAliveChance    = 0.2
	aliveChanceRandomSpan = 0.1
)

// Grid is a finite Conway's Game of Life board.
// Cells outside the grid count as dead.
type Grid struct {
	width  int
	height int
	cells  []bool
	next   []bool
}

func NewRandom(width, height int) *Grid {
	grid := NewBlank(width, height)
	aliveChance := minimumAliveChance + rand.Float64()*aliveChanceRandomSpan

	for i := range grid.cells {
		grid.cells[i] = rand.Float64() < aliveChance
	}

	return grid
}

func NewBlank(width, height int) *Grid {
	return &Grid{
		width:  width,
		height: height,
		cells:  make([]bool, width*height),
		next:   make([]bool, width*height),
	}
}

func (g *Grid) Width() int {
	return g.width
}

func (g *Grid) Height() int {
	return g.height
}

func (g *Grid) Resize(width, height int) {
	if width == g.width && height == g.height {
		return
	}

	cells := make([]bool, width*height)
	copyWidth := min(width, g.width)
	copyHeight := min(height, g.height)

	for y := 0; y < copyHeight; y++ {
		copy(cells[y*width:y*width+copyWidth], g.cells[y*g.width:y*g.width+copyWidth])
	}

	g.width = width
	g.height = height
	g.cells = cells
	g.next = make([]bool, width*height)
}

func (g *Grid) Alive(x, y int) bool {
	if x < 0 || x >= g.width || y < 0 || y >= g.height {
		return false
	}

	return g.cells[g.index(x, y)]
}

func (g *Grid) Set(x, y int, alive bool) {
	g.cells[g.index(x, y)] = alive
}

func (g *Grid) Step() {
	for y := 0; y < g.height; y++ {
		for x := 0; x < g.width; x++ {
			neighbors := g.countNeighbors(x, y)
			alive := g.Alive(x, y)
			index := g.index(x, y)

			g.next[index] = neighbors == 3 || (alive && neighbors == 2)
		}
	}

	g.cells, g.next = g.next, g.cells
}

func (g *Grid) countNeighbors(x, y int) int {
	count := 0

	for yOffset := -1; yOffset <= 1; yOffset++ {
		for xOffset := -1; xOffset <= 1; xOffset++ {
			if xOffset == 0 && yOffset == 0 {
				continue
			}

			if g.Alive(x+xOffset, y+yOffset) {
				count++
			}
		}
	}

	return count
}

func (g *Grid) index(x, y int) int {
	return y*g.width + x
}
