package main

import (
	"fmt"
	"os"

	"github.com/alecthomas/kong"
)

type GFXChrunch struct {
	Output   string `short:"o" help:"File to write to."`
	Uncrunch bool   `short:"u" help:"Uncrunch the file instead of crunching it."`
	Verbose  bool   `short:"v" help:"Print additional information to stderr."`

	File string `arg:"" help:"File to crunch/uncrunch"`
}

var cli GFXChrunch

func main() {
	ctx := kong.Parse(&cli)
	err := ctx.Run()
	ctx.FatalIfErrorf(err)
}

func (c *GFXChrunch) Run() error {
	if c.Uncrunch {
		return uncrunch(c.File, c.Output)
	} else {
		return crunch(c.File, c.Output)
	}
}

func vprintf(format string, args ...any) {
	if !cli.Verbose {
		return
	}

	fmt.Fprintf(os.Stderr, format, args...)
}
