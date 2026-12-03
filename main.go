package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/albinshr/cell/automata"
	"github.com/albinshr/cell/life"
	"github.com/albinshr/cell/ui"
)

func main() {
	if len(os.Args) > 2 {
		usage()
	}

	if len(os.Args) == 1 || os.Args[1] == "life" {
		if err := ui.Run(newLife); err != nil {
			fmt.Fprintf(os.Stderr, "cell: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if rule, ok := parseRule(os.Args[1]); ok {
		newElementary := func(width, height int) ui.Grid {
			return automata.NewElementary(width, height, rule)
		}

		if err := ui.Run(newElementary); err != nil {
			fmt.Fprintf(os.Stderr, "cell: %v\n", err)
			os.Exit(1)
		}
		return
	}

	usage()
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: cell [life|0-255]")
	os.Exit(2)
}

func parseRule(argument string) (int, bool) {
	rule, err := strconv.Atoi(argument)
	return rule, err == nil && rule >= 0 && rule <= 255
}

func newLife(width, height int) ui.Grid {
	return life.NewRandom(width, height)
}
