package main

import (
	"strings"
	"testing"

	"github.com/albinshr/cell/elementary"
)

func TestAutomatonArgumentUsesRandomRuleWithNoArguments(t *testing.T) {
	tests := []struct {
		randomRule int
		want       string
	}{
		{0, "0"},
		{30, "30"},
		{255, "255"},
	}

	for _, test := range tests {
		got, err := automatonArgument(nil, func(int) int { return test.randomRule })

		if err != nil {
			t.Fatalf("%q: got error %v, want valid", test.want, err)
		}
		if got.name != test.want {
			t.Errorf("got %q, want %q", got.name, test.want)
		}
		if got.seedPosition != elementary.SeedCenter {
			t.Errorf("got seed position %v, want %v", got.seedPosition, elementary.SeedCenter)
		}
	}
}

func TestAutomatonArgumentKeepsExplicitLife(t *testing.T) {
	got, err := automatonArgument([]string{"life"}, nil)

	if err != nil {
		t.Fatalf("got error %v, want valid", err)
	}
	if got.name != "life" {
		t.Errorf("got %q, want %q", got.name, "life")
	}
}

func TestAutomatonArgumentKeepsExplicitRules(t *testing.T) {
	for _, argument := range []string{"0", "30", "255"} {
		got, err := automatonArgument([]string{argument}, nil)

		if err != nil {
			t.Errorf("%q: got error %v, want valid", argument, err)
		}
		if got.name != argument {
			t.Errorf("got %q, want %q", got.name, argument)
		}
		if got.seedPosition != elementary.SeedCenter {
			t.Errorf("got seed position %v, want %v", got.seedPosition, elementary.SeedCenter)
		}
	}
}

func TestAutomatonArgumentAcceptsSeedPositions(t *testing.T) {
	tests := []struct {
		argument string
		want     elementary.SeedPosition
	}{
		{"left", elementary.SeedLeft},
		{"center", elementary.SeedCenter},
		{"right", elementary.SeedRight},
	}

	for _, test := range tests {
		got, err := automatonArgument([]string{"110", test.argument}, nil)

		if err != nil {
			t.Errorf("%q: got error %v, want valid", test.argument, err)
		}
		if got.name != "110" {
			t.Errorf("got rule %q, want %q", got.name, "110")
		}
		if got.seedPosition != test.want {
			t.Errorf("got seed position %v, want %v", got.seedPosition, test.want)
		}
	}
}

func TestAutomatonArgumentUsesRandomRuleWithOnlySeedPosition(t *testing.T) {
	tests := []struct {
		argument string
		want     elementary.SeedPosition
	}{
		{"left", elementary.SeedLeft},
		{"center", elementary.SeedCenter},
		{"right", elementary.SeedRight},
	}

	for _, test := range tests {
		got, err := automatonArgument([]string{test.argument}, func(int) int { return 30 })

		if err != nil {
			t.Errorf("%q: got error %v, want valid", test.argument, err)
		}
		if got.name != "30" {
			t.Errorf("%q: got rule %q, want %q", test.argument, got.name, "30")
		}
		if got.seedPosition != test.want {
			t.Errorf("%q: got seed position %v, want %v", test.argument, got.seedPosition, test.want)
		}
	}
}

func TestAutomatonArgumentRejectsUnknownAutomata(t *testing.T) {
	for _, argument := range []string{"forest-fire", "-1", "256"} {
		got, err := automatonArgument([]string{argument}, nil)
		if err == nil {
			t.Errorf("%q: got valid selection %v, want invalid", argument, got)
			continue
		}
		if !strings.Contains(err.Error(), `"`+argument+`"`) {
			t.Errorf("%q: error %q does not name the argument", argument, err)
		}
	}
}

func TestAutomatonArgumentRejectsInvalidSeedPositions(t *testing.T) {
	tests := []struct {
		arguments []string
		want      string
	}{
		{[]string{"110", "middle"}, `"middle"`},
		{[]string{"110", "rigth"}, `"rigth"`},
		{[]string{"110", "Left"}, `"Left"`},
		{[]string{"110", ""}, `""`},
		{[]string{"110", "right", "extra"}, "too many arguments"},
		{[]string{"110", "left", "right"}, "too many arguments"},
		{[]string{"life", "left"}, "life does not take a seed position"},
		{[]string{"life", "center"}, "life does not take a seed position"},
		{[]string{"life", "right"}, "life does not take a seed position"},
		{[]string{"life", "right", "extra"}, "too many arguments"},
		{[]string{"brain", "left"}, "brain does not take a seed position"},
	}

	for _, test := range tests {
		got, err := automatonArgument(test.arguments, nil)
		if err == nil {
			t.Errorf("%v: got valid selection %v, want invalid", test.arguments, got)
			continue
		}
		if !strings.Contains(err.Error(), test.want) {
			t.Errorf("%v: got error %q, want it to contain %q", test.arguments, err, test.want)
		}
	}
}

func TestRandomSelectionCanReachEveryRule(t *testing.T) {
	for rule := 0; rule < 256; rule++ {
		got, err := automatonArgument(nil, func(int) int { return rule })
		if err != nil {
			t.Fatalf("rule %d: got error %v, want valid", rule, err)
		}
		if _, ok := parseRule(got.name); !ok {
			t.Errorf("rule %d: got invalid elementary rule %q", rule, got.name)
		}
	}
}

func TestAutomatonArgumentAcceptsBrain(t *testing.T) {
	got, err := automatonArgument([]string{"brain"}, nil)
	if err != nil {
		t.Fatalf("got error %v, want valid", err)
	}
	if got.name != "brain" {
		t.Errorf("got %q, want brain", got.name)
	}
}
