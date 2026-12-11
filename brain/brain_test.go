package brain

import "testing"

func TestStepAppliesBriansBrainRules(t *testing.T) {
	tests := []struct {
		name      string
		initial   state
		neighbors []state
		want      state
	}{
		{"off without neighbors", off, nil, off},
		{"off with one firing neighbor", off, []state{firing}, off},
		{"off with two firing neighbors", off, []state{firing, off, firing}, firing},
		{"off with three firing neighbors", off, []state{firing, firing, firing}, off},
		{"off does not count dying neighbors", off, []state{firing, dying}, off},
		{"firing becomes dying", firing, nil, dying},
		{"firing does not stay firing", firing, []state{firing, firing}, dying},
		{"dying becomes off even with two neighbors", dying, []state{firing, firing}, off},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grid := newBlank(3, 3)
			grid.cells[grid.index(1, 1)] = tt.initial
			for x, cell := range tt.neighbors {
				grid.cells[grid.index(x, 0)] = cell
			}

			grid.Step()

			if got := grid.cells[grid.index(1, 1)]; got != tt.want {
				t.Errorf("center state = %d, want %d", got, tt.want)
			}
			if got := grid.Alive(1, 1); got != (tt.want == firing) {
				t.Errorf("center visible = %t, want %t", got, tt.want == firing)
			}
		})
	}
}

func TestStepReadsThePreviousGeneration(t *testing.T) {
	grid := newBlank(2, 2)
	grid.cells[0], grid.cells[1] = firing, firing

	grid.Step()
	if grid.Alive(0, 0) || grid.Alive(1, 0) || !grid.Alive(0, 1) || !grid.Alive(1, 1) {
		t.Fatal("the top pair should go dark and the bottom pair should fire together")
	}

	grid.Step()
	want := []state{off, off, dying, dying}
	for i, cell := range grid.cells {
		if cell != want[i] {
			t.Errorf("cell %d = %d, want %d", i, cell, want[i])
		}
	}
}

func TestStepDoesNotWrapGridEdges(t *testing.T) {
	grid := newBlank(5, 5)
	grid.cells[grid.index(4, 0)], grid.cells[grid.index(4, 4)] = firing, firing

	grid.Step()

	if grid.Alive(0, 0) {
		t.Error("corner incorrectly counted neighbors across opposite edges")
	}
}

func TestResizePreservesFiringAndDyingCells(t *testing.T) {
	grid := newBlank(4, 3)
	grid.cells[grid.index(1, 0)] = firing
	grid.cells[grid.index(1, 1)] = dying
	grid.cells[grid.index(3, 2)] = firing

	grid.Resize(2, 2)
	grid.Resize(3, 4)

	if grid.Width() != 3 || grid.Height() != 4 {
		t.Fatalf("size = %dx%d, want 3x4", grid.Width(), grid.Height())
	}
	for y := 0; y < grid.Height(); y++ {
		for x := 0; x < grid.Width(); x++ {
			want := off
			if x == 1 && y == 0 {
				want = firing
			}
			if x == 1 && y == 1 {
				want = dying
			}
			if got := grid.cells[grid.index(x, y)]; got != want {
				t.Errorf("cell (%d, %d) = %d, want %d", x, y, got, want)
			}
		}
	}
}
