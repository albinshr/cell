package elementary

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

// SeedPosition selects the visible column of the single live cell in the
// first generation.
type SeedPosition int

const (
	SeedCenter SeedPosition = iota
	SeedLeft
	SeedRight
)

func New(width, height, rule int) *Elementary {
	return NewWithSeed(width, height, rule, SeedCenter)
}

// NewWithSeed is like New but places the seed cell at the given position.
func NewWithSeed(width, height, rule int, position SeedPosition) *Elementary {
	grid := &Elementary{
		width:      width,
		height:     height,
		cells:      make([]bool, width*height),
		generation: 1,
		rule:       rule,
		row:        seedRow(seedX(width, position)),
	}

	if width > 0 && height > 0 {
		grid.writeVisibleRow(0)
	}

	return grid
}

// seedX returns the world x of the seed cell. Screen columns map to world
// x - width/2, so left is column 0 and right is column width-1.
func seedX(width int, position SeedPosition) int {
	switch position {
	case SeedLeft:
		return -width / 2
	case SeedRight:
		return (width - 1) / 2
	default:
		return 0
	}
}

func seedRow(x int) bitRow {
	row := bitRow{
		words:  make([]uint64, 1),
		length: 1,
		offset: x,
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

func (g *Elementary) Transitions() [8]bool {
	transitions := [8]bool{}

	for i := range transitions {
		value := 7 - i
		transitions[i] = g.child(value&4 != 0, value&2 != 0, value&1 != 0)
	}

	return transitions
}

func (g *Elementary) stepSimulation() {
	nextBackground := g.child(g.background, g.background, g.background)
	if g.row.length == 0 {
		g.background = nextBackground
		return
	}

	nextLength := g.row.length + 2
	next := newBitRow(nextLength, g.row.offset-1)

	for wordIndex := range next.words {
		center := shiftedLeftAt(g.row.words, wordIndex, 1)
		left := shiftedLeftAt(g.row.words, wordIndex, 2)
		right := wordAt(g.row.words, wordIndex)

		if g.background {
			center |= bitInWord(0, wordIndex) | bitInWord(nextLength-1, wordIndex)
			left |= bitInWord(0, wordIndex) | bitInWord(1, wordIndex)
			right |= bitInWord(g.row.length, wordIndex) | bitInWord(g.row.length+1, wordIndex)
		}

		next.words[wordIndex] = applyRuleWord(g.rule, left, center, right)
	}

	if nextLength%64 != 0 {
		next.words[len(next.words)-1] &= (uint64(1) << uint(nextLength%64)) - 1
	}

	g.row = next.trimmed(nextBackground)
	g.background = nextBackground
}

func shiftedLeftAt(words []uint64, index int, shift uint) uint64 {
	var value uint64
	if index < len(words) {
		value = words[index] << shift
	}
	if index > 0 && index-1 < len(words) {
		value |= words[index-1] >> (64 - shift)
	}
	return value
}

func wordAt(words []uint64, index int) uint64 {
	if index >= len(words) {
		return 0
	}
	return words[index]
}

func bitInWord(position, wordIndex int) uint64 {
	bitIndex := position - wordIndex*64
	if bitIndex < 0 || bitIndex >= 64 {
		return 0
	}
	return uint64(1) << uint(bitIndex)
}

func applyRuleWord(rule int, left, center, right uint64) uint64 {
	output := uint64(0)

	for neighborhood := 0; neighborhood < 8; neighborhood++ {
		if rule&(1<<neighborhood) == 0 {
			continue
		}

		term := ^uint64(0)
		if neighborhood&4 != 0 {
			term &= left
		} else {
			term &= ^left
		}
		if neighborhood&2 != 0 {
			term &= center
		} else {
			term &= ^center
		}
		if neighborhood&1 != 0 {
			term &= right
		} else {
			term &= ^right
		}
		output |= term
	}

	return output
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
