package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"tatlin.core/internal/counter"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer, stderr io.Writer) error {
	flags := flag.NewFlagSet("namecounter", flag.ContinueOnError)
	flags.SetOutput(stderr)

	sortMode := flags.String("sort", string(counter.SortNone), "output order: none, freq, name")

	if err := flags.Parse(args); err != nil {
		return err
	}

	if flags.NArg() != 1 {
		return fmt.Errorf("usage: namecounter [-sort none|freq|name] <file>")
	}

	file, err := os.Open(flags.Arg(0))
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	counts, err := counter.CountNames(file)
	if err != nil {
		return err
	}

	if err := counter.SortNames(counts, counter.SortType(*sortMode)); err != nil {
		return err
	}

	return counter.WriteNames(stdout, counts)
}
