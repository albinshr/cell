package elementary

import "testing"

func TestStepGeneratesRowsBelowFromRowAbove(t *testing.T) {
	grid := New(5, 3, 2)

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
	grid := New(1, 3, 30)

	grid.Step()
	grid.Step()

	if grid.Alive(0, 2) {
		t.Error("cell (0, 2): got alive, want dead")
	}
}

func TestInfiniteBackgroundSupportsDeadCellsBecomingAlive(t *testing.T) {
	grid := New(3, 2, 255)

	grid.Step()

	for x := 0; x < grid.Width(); x++ {
		if !grid.Alive(x, 1) {
			t.Errorf("cell (%d, 1): got dead, want alive", x)
		}
	}
}

func TestResizeKeepsWorldCellsCentered(t *testing.T) {
	grid := New(5, 3, 30)

	grid.Resize(3, 3)

	if !grid.Alive(1, 0) {
		t.Error("cell (1, 0): got dead, want alive")
	}
}

func TestInfiniteRowMatchesWideReference(t *testing.T) {
	steps := 80

	for rule := 0; rule < 256; rule++ {
		grid := New(1, steps+1, rule)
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
	grid := New(1, 6, 2)

	for step := 0; step < 5; step++ {
		grid.Step()
	}

	if grid.row.length != 1 {
		t.Errorf("stored row length: got %d, want 1", grid.row.length)
	}
}

func TestDeadPatternKeepsEmptyStorage(t *testing.T) {
	grid := New(1, 3, 0)

	grid.Step()

	if grid.row.length != 0 {
		t.Errorf("stored row length: got %d, want 0", grid.row.length)
	}
}

func TestRule0WritesDeadGenerationBelowSeed(t *testing.T) {
	grid := New(5, 3, 0)

	grid.Step()

	for x := 0; x < grid.Width(); x++ {
		if grid.Alive(x, 1) {
			t.Errorf("cell (%d, 1): got alive, want dead", x)
		}
	}
}

func TestRule0ScrollsSeedOffTop(t *testing.T) {
	grid := New(5, 2, 0)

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
	grid := New(5, 3, 30)

	grid.Step()

	want := []bool{false, true, true, true, false}
	for x, alive := range want {
		if grid.Alive(x, 1) != alive {
			t.Errorf("cell (%d, 1): got %t, want %t", x, grid.Alive(x, 1), alive)
		}
	}
}

func TestRule30ReportsKnownOutputs(t *testing.T) {
	grid := New(5, 3, 30)
	want := [8]bool{false, false, false, true, true, true, true, false}

	for i, output := range grid.Transitions() {
		if output != want[i] {
			t.Errorf("output %d: got %t, want %t", i, output, want[i])
		}
	}
}

func BenchmarkStepSimulationRule30(b *testing.B) {
	grid := New(1, 1, 30)
	for range 4096 {
		grid.stepSimulation()
	}

	row := grid.row
	background := grid.background

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		grid.row = row
		grid.background = background
		grid.stepSimulation()
	}
}

func TestSeedPositionsWriteVisibleEdges(t *testing.T) {
	tests := []struct {
		name     string
		width    int
		position SeedPosition
		wantX    int
	}{
		{"left odd width", 5, SeedLeft, 0},
		{"center odd width", 5, SeedCenter, 2},
		{"right odd width", 5, SeedRight, 4},
		{"left even width", 4, SeedLeft, 0},
		{"center even width", 4, SeedCenter, 2},
		{"right even width", 4, SeedRight, 3},
		{"left width 2", 2, SeedLeft, 0},
		{"center width 2", 2, SeedCenter, 1},
		{"right width 2", 2, SeedRight, 1},
		{"left width 1", 1, SeedLeft, 0},
		{"center width 1", 1, SeedCenter, 0},
		{"right width 1", 1, SeedRight, 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			grid := NewWithSeed(test.width, 1, 30, test.position)
			assertOnlyAlive(t, grid, 0, test.wantX)
		})
	}
}

func TestSeedPositionsSurviveStep(t *testing.T) {
	// Rule 4 maps only neighborhood 010 to alive, so a lone cell stays put.
	tests := []struct {
		name     string
		position SeedPosition
		wantX    int
	}{
		{"left", SeedLeft, 0},
		{"center", SeedCenter, 2},
		{"right", SeedRight, 4},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			grid := NewWithSeed(5, 2, 4, test.position)
			grid.Step()
			assertOnlyAlive(t, grid, 1, test.wantX)
		})
	}
}

func TestSeedPositionsZeroWidth(t *testing.T) {
	for _, position := range []SeedPosition{SeedLeft, SeedCenter, SeedRight} {
		grid := NewWithSeed(0, 3, 30, position)
		grid.Step()
		if grid.Alive(0, 0) {
			t.Errorf("position %d: cell (0, 0) alive in zero-width grid", position)
		}
	}
}

func assertOnlyAlive(t *testing.T, grid *Elementary, y, wantX int) {
	t.Helper()
	for x := 0; x < grid.Width(); x++ {
		want := x == wantX
		if got := grid.Alive(x, y); got != want {
			t.Errorf("cell (%d, %d): got %t, want %t", x, y, got, want)
		}
	}
}
