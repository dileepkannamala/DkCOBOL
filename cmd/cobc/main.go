package main

import (
	"flag"
	"fmt"
	"os"

	"cobc/internal/driver"
)

const version = "cobc 0.1.0 (COBOL 2023 subset, Windows x64)"

func main() {
	var (
		output  = flag.String("o", "", "output file base name")
		fixed   = flag.Bool("fixed", false, "use fixed source format (columns)")
		free    = flag.Bool("free", false, "use free source format (default)")
		asmS    = flag.Bool("S", false, "generate assembly only, do not assemble/link")
		keep    = flag.Bool("keep", false, "keep intermediate .asm and .obj files")
		ver     = flag.Bool("version", false, "print version and exit")
		verbose = flag.Bool("v", false, "verbose output")
	)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: cobc [options] file.cob\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *ver {
		fmt.Println(version)
		return
	}
	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}
	_ = free

	opts := driver.Options{
		Input:   flag.Arg(0),
		Output:  *output,
		Fixed:   *fixed,
		AsmOnly: *asmS,
		KeepAsm: *keep,
		Verbose: *verbose,
	}
	if err := driver.Compile(opts); err != nil {
		fmt.Fprintf(os.Stderr, "cobc: %v\n", err)
		os.Exit(1)
	}
}
