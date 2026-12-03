package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"

	"github.com/albinshr/cell/elementary"
	"github.com/albinshr/cell/life"
	"github.com/albinshr/cell/ui"
)

var version = "dev"

const synopsis = "usage: cell [life | [0-255] [left|center|right]]"

const help = synopsis + `

  life               run Conway's Game of Life
  0-255              run that elementary rule (random if omitted)
  left|center|right  where the rule's seed cell starts (default center)
  -h, --help         show this help
  -v, --version      show the version

Press q or Ctrl-C to quit.
`

type automatonSelection struct {
	name         string
	seedPosition elementary.SeedPosition
}

func main() {
	if len(os.Args) == 2 {
		switch os.Args[1] {
		case "-h", "--help":
			fmt.Fprint(os.Stdout, help)
			return
		case "-v", "--version":
			fmt.Printf("cell version %s\n", version)
			return
		}
	}

	selection, err := automatonArgument(os.Args[1:], rand.IntN)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cell: %v\n", err)
		usage()
	}

	if selection.name == "life" {
		if err := ui.Run(newLife); err != nil {
			fmt.Fprintf(os.Stderr, "cell: %v\n", err)
			os.Exit(1)
		}
		return
	}

	rule, _ := parseRule(selection.name)
	newElementary := func(width, height int) ui.Grid {
		return elementary.NewWithSeed(width, height, rule, selection.seedPosition)
	}

	if err := ui.Run(newElementary); err != nil {
		fmt.Fprintf(os.Stderr, "cell: %v\n", err)
		os.Exit(1)
	}
}

func automatonArgument(arguments []string, randomInt func(int) int) (automatonSelection, error) {
	selection := automatonSelection{seedPosition: elementary.SeedCenter}
	if len(arguments) > 2 {
		return selection, errors.New("too many arguments")
	}

	if len(arguments) == 0 {
		selection.name = strconv.Itoa(randomInt(256))
		return selection, nil
	}

	argument := arguments[0]
	if position, ok := parseSeedPosition(argument); ok && len(arguments) == 1 {
		selection.name = strconv.Itoa(randomInt(256))
		selection.seedPosition = position
		return selection, nil
	}
	if argument == "life" {
		selection.name = argument
		if len(arguments) == 2 {
			return selection, errors.New("life does not take a seed position")
		}
		return selection, nil
	}
	if _, ok := parseRule(argument); !ok {
		return selection, fmt.Errorf("unknown automaton %q (want life or a rule 0-255)", argument)
	}

	selection.name = argument
	if len(arguments) == 2 {
		position, ok := parseSeedPosition(arguments[1])
		if !ok {
			return selection, fmt.Errorf("unknown seed position %q (want left, center, or right)", arguments[1])
		}
		selection.seedPosition = position
	}

	return selection, nil
}

func parseSeedPosition(argument string) (elementary.SeedPosition, bool) {
	switch argument {
	case "left":
		return elementary.SeedLeft, true
	case "center":
		return elementary.SeedCenter, true
	case "right":
		return elementary.SeedRight, true
	default:
		return elementary.SeedCenter, false
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, synopsis)
	fmt.Fprintln(os.Stderr, "run 'cell --help' for details")
	os.Exit(2)
}

func parseRule(argument string) (int, bool) {
	rule, err := strconv.Atoi(argument)
	return rule, err == nil && rule >= 0 && rule <= 255
}

func newLife(width, height int) ui.Grid {
	return life.NewRandom(width, height)
}
