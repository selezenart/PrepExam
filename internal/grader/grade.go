package grader

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"exam02/internal/catalog"
	"exam02/internal/sandbox"
)

// compileFlags are the flags the real exam compiles with. A warning is a
// failure, so -Werror is not negotiable.
//
// Two more keep a modern compiler grading the C the subjects are written in.
// Some subjects prescribe old-style declarations such as
// ft_list_remove_if's int (*cmp)(): -std=gnu17 stops a compiler that
// defaults to C23 (GCC 15 does) from reading () as "no parameters" and
// rejecting every call, and -Wno-deprecated-non-prototype stops Clang 15+
// from failing such a call under -Werror. The exam's own compiler accepts
// both; everything else is still a warning and still a failure.
var compileFlags = []string{"-Wall", "-Wextra", "-Werror", "-std=gnu17", "-Wno-deprecated-non-prototype"}

// Grader compiles and runs candidate solutions against the reference.
//
// NM is not a field here: the only place that runs nm is objectSymbols
// (symbols.go), a package-level function that hardcodes "nm" directly and is
// also called straight from symbols_test.go. A Grader.NM field would not
// reach that call without changing objectSymbols' already-committed
// signature, so it would be configuration that silently did nothing.
type Grader struct {
	CC string
}

// New returns a Grader using the system toolchain.
func New() *Grader { return &Grader{CC: "cc"} }

// Grade compiles the candidate's file, checks it for forbidden calls, and runs
// it against the reference solution on every case.
//
// A non-nil error means grading could not be carried out — a missing compiler,
// an unwritable temporary directory. A candidate whose code is wrong is not an
// error: it is a Verdict that did not pass.
func (g *Grader) Grade(ctx context.Context, ex catalog.Exercise, srcPath string) (Verdict, error) {
	// An exercise with no cases (every level 2-4 exercise, until its driver
	// and cases are authored) has nothing to compare against. Passing one
	// through anyway would award every candidate a free OK, so this is
	// treated as grading not being possible at all — a defect in the
	// exercise's data, never the candidate's fault — rather than as a
	// verdict.
	if !ex.Gradable() {
		return Verdict{}, fmt.Errorf("exercise %s is not gradable yet: missing cases or driver", ex.Name)
	}
	src, err := os.ReadFile(srcPath)
	if errors.Is(err, fs.ErrNotExist) {
		return Verdict{
			Status:  StatusMissingFile,
			Summary: fmt.Sprintf("%s not found", ex.ExpectedFile),
		}, nil
	}
	if err != nil {
		return Verdict{}, fmt.Errorf("reading %s: %w", srcPath, err)
	}

	work, err := os.MkdirTemp("", "exam02-grade-")
	if err != nil {
		return Verdict{}, fmt.Errorf("creating work directory: %w", err)
	}
	defer os.RemoveAll(work)

	// Exercises that ship a header are compiled against it, wherever the
	// candidate's file lives. Quoted includes search the source's own
	// directory first, so a header the candidate edited in rendu/ still
	// wins for their file; the driver and reference always get this copy.
	if ex.Header != "" {
		if err := os.WriteFile(filepath.Join(work, ex.Header), []byte(ex.HeaderContent), 0o644); err != nil {
			return Verdict{}, fmt.Errorf("writing header: %w", err)
		}
	}

	// Compile the candidate.
	userObj := filepath.Join(work, "user.o")
	if out, err := g.compile(ctx, srcPath, userObj, work); err != nil {
		if errors.Is(err, errToolTimeout) {
			return Verdict{
				Status:  StatusCompileError,
				Summary: fmt.Sprintf("your file took longer than %s to compile", toolTimeout),
				Detail:  "Check your #include lines: including something that never ends, such as a device file, hangs the compiler.",
			}, nil
		}
		if !blamesSource(out, err, srcPath) {
			return Verdict{}, fmt.Errorf("the C compiler could not run, so your code was not graded: %s", toolFailure(out, err))
		}
		return Verdict{
			Status:  StatusCompileError,
			Summary: "your file did not compile with -Wall -Wextra -Werror",
			Detail:  out,
		}, nil
	}

	// Check what it calls before running anything.
	undefined, defined, err := objectSymbols(ctx, userObj)
	if err != nil {
		return Verdict{}, err
	}
	bad := Forbidden(undefined, ex.AllowedFunctions)
	bad = append(bad, ExplicitlyCalled(string(src), undefined, ex.AllowedFunctions)...)
	if len(bad) > 0 {
		return Verdict{
			Status:  StatusForbidden,
			Summary: fmt.Sprintf("forbidden function: %s", strings.Join(bad, ", ")),
			Detail:  allowedSummary(ex),
		}, nil
	}
	if ex.Kind == catalog.KindFunction && DefinesMain(defined) {
		return Verdict{
			Status:  StatusUnexpectedMain,
			Summary: "your file defines main; this exercise expects only the function",
			Detail:  "Submit " + ex.Prototype + " on its own. Comment out any main you used for testing.",
		}, nil
	}

	// Build the reference the same way.
	refPath := filepath.Join(work, "reference.c")
	if err := os.WriteFile(refPath, []byte(ex.Reference), 0o644); err != nil {
		return Verdict{}, err
	}
	refObj := filepath.Join(work, "ref.o")
	if out, err := g.compile(ctx, refPath, refObj, work); err != nil {
		return Verdict{}, fmt.Errorf("the reference solution for %s did not compile: %s", ex.Name, out)
	}

	userBin, refBin := filepath.Join(work, "user_bin"), filepath.Join(work, "ref_bin")
	var extra []string
	if ex.Kind == catalog.KindFunction {
		driverPath := filepath.Join(work, "driver.c")
		if err := os.WriteFile(driverPath, []byte(ex.Driver), 0o644); err != nil {
			return Verdict{}, err
		}
		driverObj := filepath.Join(work, "driver.o")
		// The driver is ours, not the candidate's, so its own calls are never
		// subject to the allowed-functions check.
		if out, err := g.compile(ctx, driverPath, driverObj, work); err != nil {
			return Verdict{}, fmt.Errorf("the driver for %s did not compile: %s", ex.Name, out)
		}
		extra = []string{driverObj}
	}
	if out, err := g.link(ctx, append([]string{userObj}, extra...), userBin); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			return Verdict{}, fmt.Errorf("the linker could not run, so your code was not graded: %s", toolFailure(out, err))
		}
		return Verdict{
			Status:  StatusCompileError,
			Summary: "your file compiled but did not link",
			Detail:  out,
		}, nil
	}
	if out, err := g.link(ctx, append([]string{refObj}, extra...), refBin); err != nil {
		return Verdict{}, fmt.Errorf("the reference for %s did not link: %s", ex.Name, out)
	}

	// Programs run in a directory of their own inside the work directory, so
	// a file a candidate creates or deletes never touches the directory the
	// trainer was started from.
	runDir := filepath.Join(work, "run")
	if err := os.Mkdir(runDir, 0o755); err != nil {
		return Verdict{}, fmt.Errorf("creating run directory: %w", err)
	}

	// Compare on every case, stopping at the first difference.
	timeout := time.Duration(ex.Timeout()) * time.Millisecond
	for _, c := range ex.Cases {
		if err := ctx.Err(); err != nil {
			return Verdict{}, err
		}
		want, err := sandbox.RunIn(ctx, runDir, refBin, c.Args, c.Stdin, timeout)
		if err != nil {
			return Verdict{}, fmt.Errorf("running the reference: %w", err)
		}
		if want.TimedOut || want.Signal != "" || want.OutputTruncated {
			return Verdict{}, fmt.Errorf("the reference solution for %s failed on %s (%s), so there is no answer to compare yours with; this is a problem with the exercise, not your code",
				ex.Name, describeInvocation(ex, c), referenceFailure(want))
		}
		got, err := sandbox.RunIn(ctx, runDir, userBin, c.Args, c.Stdin, timeout)
		if err != nil {
			return Verdict{}, fmt.Errorf("running your program: %w", err)
		}
		if v, ok := compare(ex, c, want, got, timeout); !ok {
			return v, nil
		}
	}
	return Verdict{Status: StatusOK, Summary: "OK"}, nil
}

// compare checks one case. The bool is false when the candidate differs.
func compare(ex catalog.Exercise, c catalog.Case, want, got sandbox.Result, timeout time.Duration) (Verdict, bool) {
	invocation := describeInvocation(ex, c)
	switch {
	case got.TimedOut:
		return Verdict{
			Status:  StatusTimeout,
			Summary: fmt.Sprintf("timed out after %s", timeout),
			Detail:  invocation + "\n\nAn infinite loop is the usual cause.",
		}, false
	case got.OutputTruncated:
		return Verdict{
			Status:  StatusWrongOutput,
			Summary: fmt.Sprintf("your program printed more than %d bytes and was stopped", sandbox.MaxOutput),
			Detail:  invocation + "\n\nA loop that never stops printing is the usual cause.",
		}, false
	case got.Signal != "":
		return Verdict{
			Status:  StatusCrash,
			Summary: crashSummary(got.Signal),
			Detail:  invocation,
		}, false
	case got.Stdout != want.Stdout:
		return Verdict{
			Status:  StatusWrongOutput,
			Summary: "wrong output",
			Detail: fmt.Sprintf("%s\n\nexpected: %s\nactual:   %s",
				invocation, visible(want.Stdout), visible(got.Stdout)),
		}, false
	case got.ExitCode != want.ExitCode:
		return Verdict{
			Status:  StatusWrongOutput,
			Summary: fmt.Sprintf("wrong exit status: expected %d, got %d", want.ExitCode, got.ExitCode),
			Detail:  invocation,
		}, false
	}
	return Verdict{}, true
}

func (g *Grader) compile(ctx context.Context, src, obj, includeDir string) (string, error) {
	args := append(append([]string{}, compileFlags...), "-I", includeDir, "-c", src, "-o", obj)
	return runTool(ctx, g.CC, args...)
}

func (g *Grader) link(ctx context.Context, objs []string, bin string) (string, error) {
	return runTool(ctx, g.CC, append(objs, "-o", bin)...)
}

// referenceFailure says how a reference run went wrong.
func referenceFailure(r sandbox.Result) string {
	switch {
	case r.TimedOut:
		return "it timed out"
	case r.Signal != "":
		return "it was killed by " + r.Signal
	default:
		return "its output was too large"
	}
}

func crashSummary(signal string) string {
	switch signal {
	case "SIGSEGV", "SIGBUS":
		return "segfault"
	case "SIGABRT":
		return "aborted"
	case "SIGFPE":
		return "arithmetic error, usually division by zero"
	default:
		return "killed by " + signal
	}
}

// describeInvocation renders the case the way the candidate would run it.
func describeInvocation(ex catalog.Exercise, c catalog.Case) string {
	parts := []string{"$> ./" + ex.Name}
	for _, a := range c.Args {
		parts = append(parts, quote(a))
	}
	line := strings.Join(parts, " ")
	if c.Stdin != "" {
		line += "\nstdin: " + visible(c.Stdin)
	}
	return line
}

func quote(s string) string {
	if s == "" || strings.ContainsAny(s, " \t\n\"") {
		return fmt.Sprintf("%q", s)
	}
	return s
}

// visible renders output so that trailing whitespace and missing newlines are
// not invisible in the diff, the way cat -e is used in the subjects.
func visible(s string) string {
	const maxShown = 4000
	cut := len(s) > maxShown
	if cut {
		s = s[:maxShown]
	}
	s = strings.ReplaceAll(s, "\n", "$\n")
	if cut {
		s += "\n... (cut)"
	}
	if s == "" {
		return "(nothing)"
	}
	return s
}

func allowedSummary(ex catalog.Exercise) string {
	if len(ex.AllowedFunctions) == 0 {
		return "This exercise allows no library functions at all."
	}
	return "This exercise allows only: " + strings.Join(ex.AllowedFunctions, ", ")
}
