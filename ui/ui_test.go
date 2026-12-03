package ui

import "testing"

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
