package ui

import (
	"testing"

	"github.com/albinshr/cell/legend"
)

func TestRuleTransitionLegendShowsDeadOutputs(t *testing.T) {
	got := ruleTransitionLegend(testTransitions([8]bool{}))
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

	got := ruleTransitionLegend(testTransitions(outputs))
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

func testTransitions(outputs [8]bool) [8]legend.Transition {
	transitions := [8]legend.Transition{}

	for i, output := range outputs {
		value := 7 - i
		transitions[i] = legend.Transition{
			Neighborhood: [3]bool{value&4 != 0, value&2 != 0, value&1 != 0},
			Output:       output,
		}
	}

	return transitions
}
