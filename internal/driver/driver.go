package driver

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	cobrt "cobc/runtime"

	"cobc/internal/codegen"
	"cobc/internal/lexer"
	"cobc/internal/parser"
	"cobc/internal/sema"
)

type Options struct {
	Input      string
	Output     string
	Fixed      bool
	AsmOnly    bool
	KeepAsm    bool
	Verbose    bool
	Libs       []string
	IncludeNap bool
}

func logf(verbose bool, f string, a ...interface{}) {
	if verbose {
		fmt.Fprintf(os.Stderr, "cobc: "+f+"\n", a...)
	}
}

func Compile(opts Options) error {
	start := time.Now()
	src, err := os.ReadFile(opts.Input)
	if err != nil {
		return fmt.Errorf("cannot read %s: %w", opts.Input, err)
	}

	format := lexer.FormatFree
	if opts.Fixed {
		format = lexer.FormatFixed
	}
	p := parser.New(string(src), format)
	prog := p.Parse()
	for _, e := range p.Errors() {
		fmt.Fprintf(os.Stderr, "%s: error: %s\n", filepath.Base(opts.Input), e)
	}
	if len(p.Errors()) > 0 {
		return fmt.Errorf("%d syntax error(s)", len(p.Errors()))
	}
	if prog.Name == "" {
		base := filepath.Base(opts.Input)
		prog.Name = strings.ToUpper(strings.TrimSuffix(base, filepath.Ext(base)))
	}

	pr := sema.Analyze(prog)
	for _, e := range pr.Errors {
		fmt.Fprintf(os.Stderr, "%s: %s\n", filepath.Base(opts.Input), e)
	}

	asm := codegen.Generate(pr)

	outBase := opts.Output
	if outBase == "" {
		outBase = strings.TrimSuffix(opts.Input, filepath.Ext(opts.Input))
	}
	asmFile := outBase + ".asm"
	objFile := outBase + ".obj"
	exeFile := outBase
	if !strings.HasSuffix(strings.ToLower(exeFile), ".exe") {
		exeFile += ".exe"
	}

	if err := os.WriteFile(asmFile, []byte(asm), 0644); err != nil {
		return err
	}
	logf(opts.Verbose, "generated %s", asmFile)

	if opts.AsmOnly {
		fmt.Printf("wrote %s\n", asmFile)
		return nil
	}

	nasm, err := exec.LookPath("nasm")
	if err != nil {
		return fmt.Errorf("nasm not found in PATH")
	}
	cmd := exec.Command(nasm, "-f", "win64", asmFile, "-o", objFile)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("nasm failed: %w", err)
	}
	logf(opts.Verbose, "assembled %s", objFile)

	runtimeObjs, err := ensureRuntime(opts.Verbose)
	if err != nil {
		return err
	}

	gcc, err := exec.LookPath("gcc")
	if err != nil {
		return fmt.Errorf("gcc not found in PATH (needed for linking)")
	}
	linkArgs := append([]string{objFile, "-o", exeFile}, runtimeObjs...)
	link := exec.Command(gcc, linkArgs...)
	link.Stderr = os.Stderr
	link.Stdout = os.Stderr
	if err := link.Run(); err != nil {
		return fmt.Errorf("link failed: %w", err)
	}
	if !opts.KeepAsm {
		os.Remove(asmFile)
		os.Remove(objFile)
	}
	logf(opts.Verbose, "linked %s in %s", exeFile, time.Since(start))
	fmt.Printf("wrote %s\n", exeFile)
	return nil
}

func ensureRuntime(verbose bool) ([]string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = os.TempDir()
	}
	dir := filepath.Join(cache, "cobc", "rt")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	sources := []string{
		"cobolrt.c", "cobolrt.h", "edit.c",
		"cobdb.c", "sqlite3.c", "sqlite3.h",
	}
	for _, name := range sources {
		data, err := cobrt.Files.ReadFile("rt/" + name)
		if err != nil {
			return nil, err
		}
		dst := filepath.Join(dir, name)
		if cur, err := os.ReadFile(dst); err == nil && string(cur) == string(data) {
			continue
		}
		if err := os.WriteFile(dst, data, 0644); err != nil {
			return nil, err
		}
	}
	gcc, err := exec.LookPath("gcc")
	if err != nil {
		return nil, fmt.Errorf("gcc not found in PATH")
	}
	units := []struct {
		src   string
		flags []string
	}{
		{"cobolrt.c", []string{"-O2"}},
		{"edit.c", []string{"-O2"}},
		{"cobdb.c", []string{"-O2"}},
		{"sqlite3.c", []string{
			"-O1", "-w",
			"-DSQLITE_THREADSAFE=0",
			"-DSQLITE_OMIT_LOAD_EXTENSION",
			"-DSQLITE_DQS=0",
			"-DSQLITE_DEFAULT_MEMSTATUS=0",
			"-DSQLITE_LIKE_DOESNT_MATCH_BLOBS",
			"-DSQLITE_OMIT_DEPRECATED",
			"-DSQLITE_OMIT_PROGRESS_CALLBACK",
			"-DSQLITE_OMIT_SHARED_CACHE",
			"-DSQLITE_USE_ALLOCA",
		}},
	}
	var objs []string
	for _, u := range units {
		obj := filepath.Join(dir, strings.TrimSuffix(u.src, ".c")+".o")
		src := filepath.Join(dir, u.src)
		need := true
		if oi, err := os.Stat(obj); err == nil {
			if si, err := os.Stat(src); err == nil && !si.ModTime().After(oi.ModTime()) {
				need = false
			}
		}
		if need {
			logf(verbose, "compiling runtime %s", u.src)
			args := append(append([]string{}, u.flags...), "-c", src, "-o", obj)
			cmd := exec.Command(gcc, args...)
			out, err := cmd.CombinedOutput()
			if err != nil {
				return nil, fmt.Errorf("runtime build failed (%s): %v\n%s", u.src, err, string(out))
			}
		}
		objs = append(objs, obj)
	}
	return objs, nil
}
