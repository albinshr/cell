package life

import "testing"

func TestStepTurnsVerticalBlinkerHorizontal(t *testing.T) {
	grid := NewBlank(5, 5)
	grid.Set(2, 1, true)
	grid.Set(2, 2, true)
	grid.Set(2, 3, true)

	grid.Step()

	want := [][]bool{
		{false, false, false, false, false},
		{false, false, false, false, false},
		{false, true, true, true, false},
		{false, false, false, false, false},
		{false, false, false, false, false},
	}

	assertGrid(t, grid, want)
}

func TestStepKeepsBlockStill(t *testing.T) {
	grid := NewBlank(4, 4)
	grid.Set(1, 1, true)
	grid.Set(2, 1, true)
	grid.Set(1, 2, true)
	grid.Set(2, 2, true)

	grid.Step()

	want := [][]bool{
		{false, false, false, false},
		{false, true, true, false},
		{false, true, true, false},
		{false, false, false, false},
	}

	assertGrid(t, grid, want)
}

func TestResizeKeepsCellsThatStillFit(t *testing.T) {
	grid := NewBlank(4, 4)
	grid.Set(2, 2, true)
	grid.Set(3, 3, true)

	grid.Resize(3, 3)

	if !grid.Alive(2, 2) {
		t.Error("cell (2, 2) was lost during resize")
	}
	if grid.Width() != 3 || grid.Height() != 3 {
		t.Errorf("size: got %dx%d, want 3x3", grid.Width(), grid.Height())
	}
}

func assertGrid(t *testing.T, grid *Grid, want [][]bool) {
	t.Helper()

	for y, row := range want {
		for x, alive := range row {
			if grid.Alive(x, y) != alive {
				t.Errorf("cell (%d, %d): got %t, want %t", x, y, grid.Alive(x, y), alive)
			}
		}
	}
}
