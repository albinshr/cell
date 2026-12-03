package main

import "testing"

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
		got, ok := automatonArgument(nil, func(int) int { return test.randomRule })

		if !ok {
			t.Fatalf("%q: got invalid selection, want valid", test.want)
		}
		if got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}

func TestAutomatonArgumentKeepsExplicitLife(t *testing.T) {
	got, ok := automatonArgument([]string{"life"}, nil)

	if !ok {
		t.Fatal("got invalid selection, want valid")
	}
	if got != "life" {
		t.Errorf("got %q, want %q", got, "life")
	}
}

func TestAutomatonArgumentKeepsExplicitRules(t *testing.T) {
	for _, argument := range []string{"0", "30", "255"} {
		got, ok := automatonArgument([]string{argument}, nil)

		if !ok {
			t.Errorf("%q: got invalid selection, want valid", argument)
		}
		if got != argument {
			t.Errorf("got %q, want %q", got, argument)
		}
	}
}

func TestAutomatonArgumentRejectsUnknownAutomata(t *testing.T) {
	for _, argument := range []string{"forest-fire", "-1", "256"} {
		if got, ok := automatonArgument([]string{argument}, nil); ok {
			t.Errorf("%q: got valid selection %q, want invalid", argument, got)
		}
	}
}

func TestRandomSelectionCanReachEveryRule(t *testing.T) {
	for rule := 0; rule < 256; rule++ {
		got, ok := automatonArgument(nil, func(int) int { return rule })
		if !ok {
			t.Fatalf("rule %d: got invalid selection, want valid", rule)
		}
		if _, ok := parseRule(got); !ok {
			t.Errorf("rule %d: got invalid elementary rule %q", rule, got)
		}
	}
}
