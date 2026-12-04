package ui

import (
	"strings"
	"testing"
	"time"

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

func TestFramePaceStartsAtInitialRate(t *testing.T) {
	interval, steps := framePace(0)

	if steps != 1 {
		t.Errorf("steps = %d, want 1", steps)
	}
	if want := time.Second / initialGenerationsPerSecond; interval != want {
		t.Errorf("interval = %v, want %v", interval, want)
	}
}

func TestGenerationRateRisesAlongSCurveToCap(t *testing.T) {
	previous := generationRate(0)

	for elapsed := 100 * time.Millisecond; elapsed <= 2*time.Minute; elapsed += 100 * time.Millisecond {
		rate := generationRate(elapsed)
		if rate <= previous || rate > maximumGenerationsPerSecond {
			t.Fatalf("rate at %v = %v, want above %v and at most %v", elapsed, rate, previous, maximumGenerationsPerSecond)
		}
		previous = rate
	}

	if previous < maximumGenerationsPerSecond*0.99 {
		t.Errorf("rate after 2m = %v, want near %v", previous, maximumGenerationsPerSecond)
	}
}

func TestFramePaceBatchesGenerationsPastFrameRate(t *testing.T) {
	interval, steps := framePace(2 * time.Minute)

	if steps != maximumGenerationsPerSecond/frameRate {
		t.Errorf("steps = %d, want %d", steps, maximumGenerationsPerSecond/frameRate)
	}
	if minimum := time.Second / frameRate; interval < minimum-time.Millisecond {
		t.Errorf("interval = %v, want at least about %v", interval, minimum)
	}
}

type plainGrid struct{}

func (plainGrid) Width() int          { return 0 }
func (plainGrid) Height() int         { return 0 }
func (plainGrid) Resize(int, int)     {}
func (plainGrid) Alive(int, int) bool { return false }
func (plainGrid) Step()               {}

func TestHelpLineWithoutRule(t *testing.T) {
	if got, want := helpLine(plainGrid{}), " r restart  q quit "; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestHelpLineShowsRuleNumberAndLegend(t *testing.T) {
	got := helpLine(elementary.New(8, 8, 30))
	want := " r restart  q quit   rule 30   ■■■→□ ■■□→□ ■□■→□ ■□□→■ □■■→■ □■□→■ □□■→■ □□□→□ "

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

func TestCellStyleSelectsNamedColor(t *testing.T) {
	tests := []struct {
		color string
		want  string
	}{
		{"red", "\x1b[0;31m"},
		{"cyan", "\x1b[0;36m"},
		{"white", "\x1b[0;37m"},
		{" CYAN ", "\x1b[0;36m"},
		{"not-a-color", colorCellStyle},
	}

	for _, test := range tests {
		t.Run(test.color, func(t *testing.T) {
			if got := cellStyle("", test.color); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestCellStyleNoColorOverridesCellColor(t *testing.T) {
	if got := cellStyle("1", "red"); got != plainCellStyle {
		t.Errorf("got %q, want %q", got, plainCellStyle)
	}
}
