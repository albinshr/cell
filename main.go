package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"

	"github.com/albinshr/cell/elementary"
	"github.com/albinshr/cell/life"
	"github.com/albinshr/cell/ui"
)

var version = "dev"

func main() {
	if len(os.Args) > 2 {
		usage()
	}

	if len(os.Args) == 2 {
		switch os.Args[1] {
		case "-h", "--help":
			fmt.Fprintln(os.Stdout, "usage: cell [life|0-255]")
			return
		case "-v", "--version":
			fmt.Printf("cell version %s\n", version)
			return
		}
	}

	argument, ok := automatonArgument(os.Args[1:], rand.IntN)
	if !ok {
		usage()
	}

	if argument == "life" {
		if err := ui.Run(newLife); err != nil {
			fmt.Fprintf(os.Stderr, "cell: %v\n", err)
			os.Exit(1)
		}
		return
	}

	rule, _ := parseRule(argument)
	newElementary := func(width, height int) ui.Grid {
		return elementary.New(width, height, rule)
	}

	if err := ui.Run(newElementary); err != nil {
		fmt.Fprintf(os.Stderr, "cell: %v\n", err)
		os.Exit(1)
	}
}

func automatonArgument(arguments []string, randomInt func(int) int) (string, bool) {
	if len(arguments) == 0 {
		return strconv.Itoa(randomInt(256)), true
	}

	argument := arguments[0]
	if argument == "life" {
		return argument, true
	}
	if _, ok := parseRule(argument); ok {
		return argument, true
	}

	return "", false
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
