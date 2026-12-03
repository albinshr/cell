package ui

import (
	"strings"
	"testing"

	"github.com/albinshr/cell/elementary"
)

func TestRuleNumberMatchesElementaryRule(t *testing.T) {
	for _, rule := range []int{0, 1, 30, 90, 110, 255} {
		if got := ruleNumber(elementary.New(8, 8, rule).Transitions()); got != rule {
			t.Errorf("rule %d: got %d", rule, got)
		}
	}
}

func TestRuleTransitionLegendShowsDeadOutputs(t *testing.T) {
	got := ruleTransitionLegend([8]bool{})
	want := "■■■→□ ■■□→□ ■□■→□ ■□□→□ □■■→□ □■□→□ □□■→□ □□□→□"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRuleTransitionLegendShowsLiveOutputs(t *testing.T) {
	outputs := [8]bool{}
	for i := range outputs {
		outputs[i] = true
	}

	got := ruleTransitionLegend(outputs)
	want := "■■■→■ ■■□→■ ■□■→■ ■□□→■ □■■→■ □■□→■ □□■→■ □□□→■"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTickPacerAcceleratesSlowly(t *testing.T) {
	pacer := newTickPacer()

	first := pacer.next()
	second := pacer.next()

	if first != initialTickInterval {
		t.Errorf("first interval = %v, want %v", first, initialTickInterval)
	}
	if second >= first {
		t.Errorf("second interval = %v, want less than %v", second, first)
	}

	want := initialTickInterval * speedupPerStepDenominator / speedupPerStepNumerator
	if second != want {
		t.Errorf("second interval = %v, want %v", second, want)
	}
}

func TestTickPacerCapsAtMaximumSpeed(t *testing.T) {
	pacer := newTickPacer()
	interval := initialTickInterval

	for range 30000 {
		interval = pacer.next()
	}

	if interval != minimumTickInterval {
		t.Errorf("interval = %v, want capped at %v", interval, minimumTickInterval)
	}
}

type plainGrid struct{}

func (plainGrid) Width() int          { return 0 }
func (plainGrid) Height() int         { return 0 }
func (plainGrid) Resize(int, int)     {}
func (plainGrid) Alive(int, int) bool { return false }
func (plainGrid) Step()               {}

func TestHelpLineWithoutRule(t *testing.T) {
	if got, want := helpLine(plainGrid{}), " q quit "; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestHelpLineShowsRuleNumberAndLegend(t *testing.T) {
	got := helpLine(elementary.New(8, 8, 30))
	want := " q quit   rule 30   ■■■→□ ■■□→□ ■□■→□ ■□□→■ □■■→■ □■□→■ □□■→■ □□□→□ "

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestWriteLimitedTruncatesByRune(t *testing.T) {
	var frame strings.Builder
	writeLimited(&frame, " q quit   rule 30   ■■■→□", 22)

	if got, want := frame.String(), " q quit   rule 30   ■■"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCellStyleRespectsNoColor(t *testing.T) {
	if got := cellStyle(""); got != colorCellStyle {
		t.Errorf("NO_COLOR unset: got %q, want %q", got, colorCellStyle)
	}
	if got := cellStyle("1"); got != plainCellStyle {
		t.Errorf("NO_COLOR=1: got %q, want %q", got, plainCellStyle)
	}
}
