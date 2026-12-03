package automata

import "testing"

func TestStepGeneratesRowsBelowFromRowAbove(t *testing.T) {
	grid := NewElementary(5, 3, 2)

	grid.Step()

	if !grid.Alive(1, 1) {
		t.Error("cell (1, 1): got dead, want alive")
	}

	grid.Step()

	if !grid.Alive(0, 2) {
		t.Error("cell (0, 2): got dead, want alive")
	}
}

func TestOffscreenCellsAffectVisibleGeneration(t *testing.T) {
	grid := NewElementary(1, 3, 30)

	grid.Step()
	grid.Step()

	if grid.Alive(0, 2) {
		t.Error("cell (0, 2): got alive, want dead")
	}
}

func TestInfiniteBackgroundSupportsDeadCellsBecomingAlive(t *testing.T) {
	grid := NewElementary(3, 2, 255)

	grid.Step()

	for x := 0; x < grid.Width(); x++ {
		if !grid.Alive(x, 1) {
			t.Errorf("cell (%d, 1): got dead, want alive", x)
		}
	}
}

func TestResizeKeepsWorldCellsCentered(t *testing.T) {
	grid := NewElementary(5, 3, 30)

	grid.Resize(3, 3)

	if !grid.Alive(1, 0) {
		t.Error("cell (1, 0): got dead, want alive")
	}
}

func TestInfiniteRowMatchesWideReference(t *testing.T) {
	steps := 80

	for rule := 0; rule < 256; rule++ {
		grid := NewElementary(1, steps+1, rule)
		for step := 0; step < steps; step++ {
			grid.Step()
		}

		reference := referenceRow(rule, steps)
		center := len(reference) / 2

		for x := -steps; x <= steps; x++ {
			if grid.valueAt(x) != reference[center+x] {
				t.Errorf("rule %d cell %d: got %t, want %t", rule, x, grid.valueAt(x), reference[center+x])
			}
		}
	}
}

func referenceRow(rule, steps int) []bool {
	width := 6*steps + 1
	row := make([]bool, width)
	row[width/2] = true

	for step := 0; step < steps; step++ {
		next := make([]bool, width)
		for x := 0; x < width; x++ {
			neighborhood := 0
			if x > 0 && row[x-1] {
				neighborhood |= 4
			}
			if row[x] {
				neighborhood |= 2
			}
			if x+1 < width && row[x+1] {
				neighborhood |= 1
			}
			next[x] = rule&(1<<neighborhood) != 0
		}
		row = next
	}

	return row
}

func TestMovingPatternKeepsCompactStorage(t *testing.T) {
	grid := NewElementary(1, 6, 2)

	for step := 0; step < 5; step++ {
		grid.Step()
	}

	if grid.row.length != 1 {
		t.Errorf("stored row length: got %d, want 1", grid.row.length)
	}
}

func TestDeadPatternKeepsEmptyStorage(t *testing.T) {
	grid := NewElementary(1, 3, 0)

	grid.Step()

	if grid.row.length != 0 {
		t.Errorf("stored row length: got %d, want 0", grid.row.length)
	}
}

func TestRule0WritesDeadGenerationBelowSeed(t *testing.T) {
	grid := NewElementary(5, 3, 0)

	grid.Step()

	for x := 0; x < grid.Width(); x++ {
		if grid.Alive(x, 1) {
			t.Errorf("cell (%d, 1): got alive, want dead", x)
		}
	}
}

func TestRule0ScrollsSeedOffTop(t *testing.T) {
	grid := NewElementary(5, 2, 0)

	grid.Step()
	grid.Step()

	for y := 0; y < grid.Height(); y++ {
		for x := 0; x < grid.Width(); x++ {
			if grid.Alive(x, y) {
				t.Errorf("cell (%d, %d): got alive, want dead", x, y)
			}
		}
	}
}

func TestRule30WritesKnownFirstGeneration(t *testing.T) {
	grid := NewElementary(5, 3, 30)

	grid.Step()

	want := []bool{false, true, true, true, false}
	for x, alive := range want {
		if grid.Alive(x, 1) != alive {
			t.Errorf("cell (%d, 1): got %t, want %t", x, grid.Alive(x, 1), alive)
		}
	}
}

func TestTransitionsUseWolframNeighborhoodOrder(t *testing.T) {
	grid := NewElementary(5, 3, 0)
	transitions := grid.Transitions()

	if transitions[0].Neighborhood != [3]bool{true, true, true} {
		t.Errorf("first neighborhood: got %v", transitions[0].Neighborhood)
	}
	if transitions[7].Neighborhood != [3]bool{false, false, false} {
		t.Errorf("last neighborhood: got %v", transitions[7].Neighborhood)
	}
}

func TestRule30ReportsKnownOutputs(t *testing.T) {
	grid := NewElementary(5, 3, 30)
	want := [8]bool{false, false, false, true, true, true, true, false}

	for i, transition := range grid.Transitions() {
		if transition.Output != want[i] {
			t.Errorf("output %d: got %t, want %t", i, transition.Output, want[i])
		}
	}
}
