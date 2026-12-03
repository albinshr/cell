package ui

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/albinshr/cell/legend"
	"golang.org/x/term"
)

const (
	initialTicksPerSecond = 8
	maximumTicksPerSecond = 60

	speedupPerStepNumerator   = 101
	speedupPerStepDenominator = 100

	initialTickInterval = time.Second / initialTicksPerSecond
	minimumTickInterval = time.Second / maximumTicksPerSecond

	deadCell = " "

	cellColor  = "\x1b[0m"
	resetColor = "\x1b[7m"

	helpText  = "q quit"
	helpLines = 1

	enterScreen = "\x1b[?1049h\x1b[?25l\x1b[2J"
	exitScreen  = "\x1b[?25h\x1b[?1049l"
	clearScreen = "\x1b[2J"
	ctrlC       = 3

	brailleWidth  = 2
	brailleHeight = 4
	brailleBase   = 0x2800
)

// Grid is the small interface the terminal UI needs from any automaton.
type Grid interface {
	Width() int
	Height() int
	Resize(width, height int)
	Alive(x, y int) bool
	Step()
}

// GridFactory creates an automaton that fits the current terminal.
type GridFactory func(width, height int) Grid

type tickPacer struct {
	interval time.Duration
}

func newTickPacer() tickPacer {
	return tickPacer{interval: initialTickInterval}
}

func (p *tickPacer) next() time.Duration {
	interval := p.interval
	if interval <= minimumTickInterval {
		return minimumTickInterval
	}

	p.interval = interval * speedupPerStepDenominator / speedupPerStepNumerator
	if p.interval < minimumTickInterval {
		p.interval = minimumTickInterval
	}

	return interval
}

type transitionProvider interface {
	Transitions() [8]legend.Transition
}

// Braille dots are numbered:
// 1 4
// 2 5
// 3 6
// 7 8
var brailleDotBits = [brailleWidth][brailleHeight]int{
	{0x01, 0x02, 0x04, 0x40},
	{0x08, 0x10, 0x20, 0x80},
}

type renderer struct {
	rows     int
	columns  int
	previous []int
	frame    strings.Builder
}

// Run displays a grid automaton until the user quits.
func Run(newGrid GridFactory) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return errors.New("needs an interactive terminal")
	}

	width, height, showHelp, err := boardSize()
	if err != nil {
		return err
	}

	previousState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return err
	}
	defer term.Restore(int(os.Stdin.Fd()), previousState)

	fmt.Print(enterScreen)
	defer fmt.Print(exitScreen)

	grid := newGrid(width, height)
	screen := &renderer{}
	keys := readKeys()
	pacer := newTickPacer()
	timer := time.NewTimer(pacer.next())
	defer timer.Stop()

	screen.render(grid, showHelp)

	for {
		select {
		case key, ok := <-keys:
			if !ok || key == 'q' || key == ctrlC {
				return nil
			}
		case <-timer.C:
			timer.Reset(pacer.next())

			width, height, showHelp, err := boardSize()
			if err != nil {
				return err
			}

			if width != grid.Width() || height != grid.Height() {
				grid.Resize(width, height)
				fmt.Print(clearScreen)
			}

			grid.Step()
			screen.render(grid, showHelp)
		}
	}
}

func boardSize() (width, height int, showHelp bool, err error) {
	width, height, err = term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return 0, 0, false, err
	}

	showHelp = height > helpLines
	if showHelp {
		height -= helpLines
	}

	// One terminal character holds a tiny two-by-four cell grid.
	width *= brailleWidth
	height *= brailleHeight

	return width, height, showHelp, nil
}

func (r *renderer) render(grid Grid, showHelp bool) {
	terminalRows := (grid.Height() + brailleHeight - 1) / brailleHeight
	terminalColumns := (grid.Width() + brailleWidth - 1) / brailleWidth
	redrawAll := r.rows != terminalRows || r.columns != terminalColumns

	if redrawAll {
		r.rows = terminalRows
		r.columns = terminalColumns
		r.previous = make([]int, terminalRows*terminalColumns)
	}

	frame := &r.frame
	frame.Reset()
	frame.WriteString(cellColor)
	wroteCells := false

	for terminalY := 0; terminalY < terminalRows; terminalY++ {
		for terminalX := 0; terminalX < terminalColumns; {
			index := terminalY*terminalColumns + terminalX
			bits := brailleBitsAt(grid, terminalX*brailleWidth, terminalY*brailleHeight)

			if !redrawAll && bits == r.previous[index] {
				terminalX++
				continue
			}

			writeCursorPosition(frame, terminalY+1, terminalX+1)
			wroteCells = true

			for terminalX < terminalColumns {
				index = terminalY*terminalColumns + terminalX
				bits = brailleBitsAt(grid, terminalX*brailleWidth, terminalY*brailleHeight)

				if !redrawAll && bits == r.previous[index] {
					break
				}

				r.previous[index] = bits
				if bits == 0 {
					frame.WriteString(deadCell)
				} else {
					frame.WriteRune(rune(brailleBase + bits))
				}
				terminalX++
			}
		}
	}

	if !wroteCells {
		return
	}

	frame.WriteString(resetColor)

	if redrawAll && showHelp {
		writeHelp(frame, terminalRows, terminalColumns, grid)
	}

	os.Stdout.WriteString(frame.String())
}

func writeHelp(frame *strings.Builder, terminalRows, terminalColumns int, grid Grid) {
	transitions, hasTransitions := grid.(transitionProvider)
	legendSeparator := " "

	helpLine := helpText
	if hasTransitions {
		helpLine = helpText + legendSeparator + ruleTransitionLegend(transitions.Transitions())
	}

	writeCursorPosition(frame, terminalRows+helpLines, 1)
	writeLimited(frame, helpLine, terminalColumns)
}

func ruleTransitionLegend(transitions [8]legend.Transition) string {
	var legendText strings.Builder

	for i, transition := range transitions {
		if i != 0 {
			legendText.WriteByte(' ')
		}
		writeTransition(&legendText, transition.Neighborhood, transition.Output)
	}

	return legendText.String()
}

func writeTransition(legendText *strings.Builder, inputs [3]bool, output bool) {
	for _, input := range inputs {
		writeLegendCell(legendText, input)
	}
	legendText.WriteRune('→')
	writeLegendCell(legendText, output)
}

func writeLegendCell(legendText *strings.Builder, alive bool) {
	if alive {
		legendText.WriteRune('■')
	} else {
		legendText.WriteRune('□')
	}
}

func writeLimited(frame *strings.Builder, text string, width int) {
	for _, symbol := range text {
		if width == 0 {
			return
		}
		frame.WriteRune(symbol)
		width--
	}
}

func writeCursorPosition(frame *strings.Builder, row, column int) {
	frame.WriteString("\x1b[")
	frame.WriteString(strconv.Itoa(row))
	frame.WriteByte(';')
	frame.WriteString(strconv.Itoa(column))
	frame.WriteByte('H')
}

func brailleBitsAt(grid Grid, left, top int) int {
	bits := 0

	for yOffset := 0; yOffset < brailleHeight; yOffset++ {
		for xOffset := 0; xOffset < brailleWidth; xOffset++ {
			if grid.Alive(left+xOffset, top+yOffset) {
				bits |= brailleDotBits[xOffset][yOffset]
			}
		}
	}

	return bits
}

func readKeys() <-chan byte {
	keys := make(chan byte)

	go func() {
		defer close(keys)
		key := make([]byte, 1)

		for {
			count, err := os.Stdin.Read(key)
			if err != nil || count == 0 {
				return
			}
			keys <- key[0]
		}
	}()

	return keys
}
