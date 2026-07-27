package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
)

type exitCode int

const (
	EXIT_OK     exitCode = 0
	EXIT_FAILED exitCode = 1
	EXIT_USAGE  exitCode = 2
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("jaws", flag.ContinueOnError)
	fs.SetOutput(stderr)
	showVersion := fs.Bool("version", false, "print version and exit")

	if err := fs.Parse(args); err != nil {
		return int(EXIT_FAILED)
	}

	if *showVersion {
		if _, err := fmt.Fprintln(stdout, buildVersion()); err != nil {
			return int(EXIT_FAILED)
		}
		return int(EXIT_OK)
	}

	if _, err := fmt.Fprintln(stderr, "usage: jaws --version"); err != nil {
		return int(EXIT_FAILED)
	}

	return int(EXIT_USAGE)
}

func buildVersion() string {
	if version != "dev" {
		return version
	}

	info, ok := debug.ReadBuildInfo()
	if !ok {
		return version
	}

	if v := info.Main.Version; v != "" && v != "(devel)" {
		return v
	}

	var rev, dirty string
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			if s.Value == "true" {
				dirty = "-dirty"
			}
		}
	}

	if rev == "" {
		return version
	}

	if len(rev) > 7 {
		rev = rev[:7]
	}

	return rev + dirty
}
