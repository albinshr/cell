package brain

import "math/rand/v2"

type state uint8

const (
	off state = iota
	firing
	dying
)

const (
	minimumFiringChance    = 0.2
	firingChanceRandomSpan = 0.1
)

// Grid is a finite Brian's Brain board. Cells outside the grid count as off.
type Grid struct {
	width, height int
	cells, next   []state
}

// NewRandom creates a board with a random set of firing cells.
func NewRandom(width, height int) *Grid {
	grid := newBlank(width, height)
	chance := minimumFiringChance + rand.Float64()*firingChanceRandomSpan
	for i := range grid.cells {
		if rand.Float64() < chance {
			grid.cells[i] = firing
		}
	}

	return grid
}

func newBlank(width, height int) *Grid {
	return &Grid{
		width:  width,
		height: height,
		cells:  make([]state, width*height),
		next:   make([]state, width*height),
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

	cells := make([]state, width*height)
	copyWidth := min(width, g.width)
	copyHeight := min(height, g.height)
	for y := 0; y < copyHeight; y++ {
		copy(cells[y*width:y*width+copyWidth], g.cells[y*g.width:y*g.width+copyWidth])
	}

	g.width = width
	g.height = height
	g.cells = cells
	g.next = make([]state, width*height)
}

// Alive reports whether a cell is firing. Dying cells stay dark.
func (g *Grid) Alive(x, y int) bool {
	if x < 0 || x >= g.width || y < 0 || y >= g.height {
		return false
	}

	return g.cells[g.index(x, y)] == firing
}

func (g *Grid) Step() {
	for y := 0; y < g.height; y++ {
		for x := 0; x < g.width; x++ {
			index := g.index(x, y)
			next := off
			switch g.cells[index] {
			case firing:
				next = dying
			case off:
				if g.firingNeighbors(x, y) == 2 {
					next = firing
				}
			}
			g.next[index] = next
		}
	}

	g.cells, g.next = g.next, g.cells
}

func (g *Grid) firingNeighbors(x, y int) int {
	count := 0
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if (dx != 0 || dy != 0) && g.Alive(x+dx, y+dy) {
				count++
			}
		}
	}

	return count
}

func (g *Grid) index(x, y int) int {
	return y*g.width + x
}
