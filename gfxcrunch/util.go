package main

import (
	"os"
	"path"
	"strings"
)

func openInputFile(p string) (*os.File, error) {
	if p == "-" {
		return os.Stdin, nil
	}

	vprintf("opening %q", p)
	return os.Open(p)
}

func openOutputFile(p string, inputPath string, fallbackExtn string) (*os.File, error) {
	if p == "" {
		if inputPath == "-" {
			p = "-"
		} else {
			baseName := path.Base(inputPath)
			dotIndex := strings.LastIndex(baseName, ".")
			if dotIndex >= 0 {
				p = path.Join(path.Dir(inputPath), baseName[:dotIndex]+fallbackExtn)
			} else {
				p = inputPath + fallbackExtn
			}
		}
	}

	vprintf("creating %q", p)

	if p == "-" {
		return os.Stdout, nil
	}

	return os.Create(p)
}
