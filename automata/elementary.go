package automata

import "github.com/albinshr/cell/legend"

type Elementary struct {
	width      int
	height     int
	cells      []bool
	generation int
	rule       int
	row        bitRow
	background bool
}

type bitRow struct {
	words  []uint64
	length int
	offset int
}

func NewElementary(width, height, rule int) *Elementary {
	grid := &Elementary{
		width:      width,
		height:     height,
		cells:      make([]bool, width*height),
		generation: 1,
		rule:       rule,
		row:        seedRow(),
	}

	if width > 0 && height > 0 {
		grid.writeVisibleRow(0)
	}

	return grid
}

func seedRow() bitRow {
	row := bitRow{
		words:  make([]uint64, 1),
		length: 1,
	}
	row.setBit(0)
	return row
}

func newBitRow(length, offset int) bitRow {
	return bitRow{
		words:  make([]uint64, (length+63)/64),
		length: length,
		offset: offset,
	}
}

func (r bitRow) valueAt(x int, background bool) bool {
	index := x - r.offset
	if index < 0 || index >= r.length {
		return background
	}

	return r.bit(index)
}

func (r bitRow) bit(index int) bool {
	return r.words[index/64]&(uint64(1)<<uint(index%64)) != 0
}

func (r *bitRow) setBit(index int) {
	r.words[index/64] |= uint64(1) << uint(index%64)
}

func (r bitRow) trimmed(background bool) bitRow {
	start := 0
	for start < r.length && r.bit(start) == background {
		start++
	}

	end := r.length
	for end > start && r.bit(end-1) == background {
		end--
	}

	if start == end {
		return bitRow{}
	}
	if start == 0 && end == r.length {
		return r
	}

	trimmed := newBitRow(end-start, r.offset+start)
	for i := 0; i < trimmed.length; i++ {
		if r.bit(start + i) {
			trimmed.setBit(i)
		}
	}
	return trimmed
}

func (g *Elementary) Width() int {
	return g.width
}

func (g *Elementary) Height() int {
	return g.height
}

func (g *Elementary) Resize(width, height int) {
	if width == g.width && height == g.height {
		return
	}

	cells := make([]bool, width*height)
	copyHeight := min(height, g.height)

	for y := 0; y < copyHeight; y++ {
		for x := 0; x < width; x++ {
			worldX := x - width/2
			oldX := worldX + g.width/2

			if oldX >= 0 && oldX < g.width {
				cells[y*width+x] = g.cells[y*g.width+oldX]
			}
		}
	}

	g.width = width
	g.height = height
	g.cells = cells
	g.generation = min(g.generation, height)
}

func (g *Elementary) Alive(x, y int) bool {
	if x < 0 || x >= g.width || y < 0 || y >= g.height {
		return false
	}

	return g.cells[y*g.width+x]
}

func (g *Elementary) Step() {
	if g.width == 0 || g.height == 0 {
		return
	}

	g.stepSimulation()

	if g.generation < g.height {
		g.writeVisibleRow(g.generation)
		g.generation++
		return
	}

	copy(g.cells, g.cells[g.width:])
	g.writeVisibleRow(g.height - 1)
}

func (g *Elementary) Transitions() [8]legend.Transition {
	transitions := [8]legend.Transition{}

	for i := range transitions {
		value := 7 - i
		neighborhood := [3]bool{value&4 != 0, value&2 != 0, value&1 != 0}
		transitions[i] = legend.Transition{
			Neighborhood: neighborhood,
			Output:       g.child(neighborhood[0], neighborhood[1], neighborhood[2]),
		}
	}

	return transitions
}

func (g *Elementary) stepSimulation() {
	nextBackground := g.child(g.background, g.background, g.background)
	if g.row.length == 0 {
		g.background = nextBackground
		return
	}

	next := newBitRow(g.row.length+2, g.row.offset-1)
	for i := 0; i < next.length; i++ {
		x := next.offset + i
		left := g.row.valueAt(x-1, g.background)
		center := g.row.valueAt(x, g.background)
		right := g.row.valueAt(x+1, g.background)

		if g.child(left, center, right) {
			next.setBit(i)
		}
	}

	g.row = next.trimmed(nextBackground)
	g.background = nextBackground
}

func (g *Elementary) writeVisibleRow(y int) {
	for x := 0; x < g.width; x++ {
		g.cells[y*g.width+x] = g.valueAt(x - g.width/2)
	}
}

func (g *Elementary) valueAt(x int) bool {
	return g.row.valueAt(x, g.background)
}

func (g *Elementary) child(left, center, right bool) bool {
	neighborhood := 0
	if left {
		neighborhood |= 4
	}
	if center {
		neighborhood |= 2
	}
	if right {
		neighborhood |= 1
	}

	return g.rule&(1<<neighborhood) != 0
}
