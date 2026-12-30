// Command research rebuilds the datasets of the housing observatory.
package main

import (
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/lucascust2/real-estate-speculation/internal/city"
	"github.com/lucascust2/real-estate-speculation/internal/globe"
	"github.com/lucascust2/real-estate-speculation/internal/housing"
	"github.com/lucascust2/real-estate-speculation/internal/source"
	"github.com/lucascust2/real-estate-speculation/internal/transfers"
)

type command struct {
	usage string
	run   func(root string, args []string) error
}

func paths(args []string, count int) ([]string, error) {
	if len(args) < count {
		return nil, errors.New("missing directory")
	}
	result := slices.Clone(args)
	for i := range count {
		abs, err := filepath.Abs(args[i])
		if err != nil {
			return nil, err
		}
		result[i] = abs
	}
	return result, nil
}

func directory(run func(root, dir string) error) command {
	return command{"<private inputs>", func(root string, args []string) error {
		p, err := paths(args, 1)
		if err != nil {
			return err
		}
		if len(p) != 1 {
			return errors.New("expected one directory")
		}
		return run(root, p[0])
	}}
}

func stage(run func(globe.Builder, string) error) command {
	return directory(func(root, dir string) error { return run(globe.New(root), dir) })
}

var commands = map[string]command{
	"markets":       stage(globe.Builder.Markets),
	"places":        stage(globe.Builder.Places),
	"new-york":      stage(globe.Builder.NewYork),
	"sao-paulo":     stage(globe.Builder.SaoPaulo),
	"atlanta":       stage(globe.Builder.Atlanta),
	"footprints":    stage(globe.Builder.Extract),
	"neighborhoods": stage(globe.Builder.Neighborhoods),
	"roofs":         {"", func(root string, _ []string) error { return globe.New(root).Roofs() }},
	"refresh": {"[-inputs dir] [-check]", func(root string, args []string) error {
		flags := flag.NewFlagSet("refresh", flag.ExitOnError)
		inputs := flags.String("inputs", "", "existing source directory outside Git")
		check := flags.Bool("check", false, "require identical files, write nothing to data")
		flags.Parse(args)
		if *inputs != "" {
			abs, err := filepath.Abs(*inputs)
			if err != nil {
				return err
			}
			*inputs = abs
		}
		return globe.New(root).Refresh(*inputs, *check)
	}},
	"housing": {"[-download] <external inputs> <new database>", func(root string, args []string) error {
		flags := flag.NewFlagSet("housing", flag.ExitOnError)
		download := flags.Bool("download", false, "retrieve the inputs into a fresh external folder first")
		flags.Parse(args)
		if flags.NArg() != 2 {
			return errors.New("expected an input folder and an output database")
		}
		p, err := paths(flags.Args(), 2)
		if err != nil {
			return err
		}
		return housing.Build(root, p[0], p[1], *download)
	}},
	"inflation": directory(func(_, dir string) error { return housing.Inflation(dir, os.Stdout) }),
	"renters": {"<pnad25.zip>", func(_ string, args []string) error {
		if len(args) != 1 {
			return errors.New("expected the survey archive")
		}
		return housing.Replicates(args[0], os.Stdout)
	}},
	"transfers": {"[-download] <external inputs> <output.json>", func(root string, args []string) error {
		flags := flag.NewFlagSet("transfers", flag.ExitOnError)
		download := flags.Bool("download", false, "retrieve the inputs into a fresh external folder first")
		flags.Parse(args)
		if flags.NArg() != 2 {
			return errors.New("expected an input folder and an output file")
		}
		p, err := paths(flags.Args(), 2)
		if err != nil {
			return err
		}
		return transfers.Run(root, p[0], p[1], *download, os.Stdout)
	}},
	"history":      directory(city.History),
	"city-inputs":  directory(city.Acquire),
	"city-publish": directory(city.Publish),
	"city-study": {"<private inputs> [BR] [US]", func(root string, args []string) error {
		p, err := paths(args, 1)
		if err != nil {
			return err
		}
		return city.Study(root, p[0], p[1:])
	}},
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: go run ./cmd/research <command> [arguments]")
	for _, name := range slices.Sorted(maps.Keys(commands)) {
		fmt.Fprintln(os.Stderr, " ", name, commands[name].usage)
	}
}

func main() {
	if len(os.Args) < 2 || commands[os.Args[1]].run == nil {
		usage()
		os.Exit(2)
	}
	root, err := source.Root()
	if err == nil {
		err = commands[os.Args[1]].run(root, os.Args[2:])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
