package main

import (
	"errors"
	"flag"
)

// parseArgs reads one file name with flags before or after it.
func parseArgs(flags *flag.FlagSet, args []string) (string, error) {
	if err := flags.Parse(args); err != nil {
		return "", err
	}
	if flags.NArg() == 0 {
		return "", errors.New("which file?")
	}
	file := flags.Arg(0)
	if err := flags.Parse(flags.Args()[1:]); err != nil {
		return "", err
	}
	if flags.NArg() > 0 {
		return "", errors.New("only one file at a time")
	}
	return file, nil
}
