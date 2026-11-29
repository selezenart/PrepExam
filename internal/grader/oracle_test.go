package grader

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"exam02/internal/catalog"
	"exam02/internal/sandbox"
)

// oracleDir holds, for each exercise, an independent implementation of it
// (oracle.c) and optionally more inputs than its cases.txt has (extra.txt,
// in the same format).
//
// An oracle is written differently from the reference on purpose. Where libc
// already does the job (strcmp, atoi, qsort, printf("%x")) it simply calls
// libc; elsewhere it takes another route (strtok for word splitting, ctype on
// unsigned char for letters, trial division to sqrt for primes). Two
// independent programs agreeing is evidence that neither has the bug a
// candidate would otherwise inherit from the reference.
const oracleDir = "testdata/oracles"

// oracleExempt lists gradable exercises that have no oracle, and why.
var oracleExempt = map[string]string{
	"flood_fill":        "the driver builds a 2D map; an independent fill is the reference again",
	"ft_list_foreach":   "linked-list exercises are a single obvious loop; the reference is the oracle",
	"ft_list_remove_if": "linked-list exercises are a single obvious loop; the reference is the oracle",
	"ft_list_size":      "linked-list exercises are a single obvious loop; the reference is the oracle",
	"sort_list":         "linked-list exercises are a single obvious loop; the reference is the oracle",
}

// oracleDivergence is an input on which the reference is known to disagree
// with its oracle, and why. These are bugs every candidate is currently
// graded against; they are kept out of extra.txt so the suite stays green,
// and checked here so that the entry is removed once the reference is fixed.
type oracleDivergence struct {
	Args []string
	Why  string
	// SignedCharOnly marks a divergence that exists only where plain char
	// is signed (x86, and every Apple target); where it is unsigned (Linux
	// on arm64 and others) the reference happens to agree.
	SignedCharOnly bool
}

var oracleDivergences = map[string][]oracleDivergence{
	"ft_strcmp": {
		{Args: []string{"\u00e9", "a"}, SignedCharOnly: true,
			Why: "strcmp compares bytes as unsigned char; the reference subtracts plain chars, so a byte >= 0x80 sorts before 'a'"},
		{Args: []string{"a", "\u00e9"}, SignedCharOnly: true, Why: "same as above, reversed"},
		{Args: []string{"\u007f", "\u0080"}, SignedCharOnly: true, Why: "same as above: 0x80 is negative as a signed char"},
		{Args: []string{"aé", "a"}, SignedCharOnly: true,
			Why: "the longer string compares as smaller: the reference subtracts '\\0' from a negative char"},
	},
	"ft_atoi_base": {
		{Args: []string{"12", "2"}, Why: "the subject trims digits to the base, but the reference accepts '2' in base 2 and returns 4"},
		{Args: []string{"a", "10"}, Why: "the reference accepts 'a' in base 10 and returns 10"},
		{Args: []string{"1-1", "10"}, Why: "the reference skips characters it does not recognise instead of stopping, and returns 11"},
		{Args: []string{"--1", "10"}, Why: "a '-' counts only as the first character, but the reference skips the second one and returns -1"},
	},
}

// plainCharIsSigned reports whether char is signed on the platform the C
// compiler targets, which is the platform the tests run on.
func plainCharIsSigned() bool {
	if runtime.GOOS == "darwin" {
		return true
	}
	switch runtime.GOARCH {
	case "arm64", "arm", "ppc64", "ppc64le", "s390x", "riscv64":
		return false
	}
	return true
}

// TestReferencesAgreeWithIndependentOracles runs every reference solution and
// its oracle on the exercise's cases plus the extra inputs, and reports every
// input on which they differ. A difference means either the reference has a
// bug that every candidate is being graded against, or the oracle misreads
// the subject; check the subject to tell which.
func TestReferencesAgreeWithIndependentOracles(t *testing.T) {
	requireCC(t)
	c, err := catalog.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(oracleDir)
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		have[name] = true
		ex, ok := c.ByName(name)
		if !ok {
			t.Errorf("%s/%s names no exercise in the catalog", oracleDir, name)
			continue
		}
		oracle, err := os.ReadFile(filepath.Join(oracleDir, name, "oracle.c"))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		var extra []catalog.Case
		if b, err := os.ReadFile(filepath.Join(oracleDir, name, "extra.txt")); err == nil {
			if extra, err = catalog.ParseCases(string(b)); err != nil {
				t.Errorf("%s/extra.txt: %v", name, err)
				continue
			}
		} else if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: %v", name, err)
			continue
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()
			refBin := buildReference(t, ex)
			oracleBin := buildWith(t, ex, string(oracle))
			agree := func(c catalog.Case) (bool, string) {
				want := runCase(t, ex, oracleBin, c)
				got := runCase(t, ex, refBin, c)
				if want == got {
					return true, ""
				}
				return false, fmt.Sprintf("%s\noracle:    %s\nreference: %s",
					describeInvocation(ex, c), want, got)
			}
			for _, c := range append(append([]catalog.Case{}, ex.Cases...), extra...) {
				if ok, diff := agree(c); !ok {
					t.Errorf("the reference disagrees with an independent implementation\n%s", diff)
				}
			}
			for _, d := range oracleDivergences[name] {
				ok, _ := agree(catalog.Case{Args: d.Args})
				expectDiverge := !d.SignedCharOnly || plainCharIsSigned()
				switch {
				case ok && expectDiverge:
					t.Errorf("%s now agrees with the oracle on %q (listed as: %s); remove it from oracleDivergences and add it to extra.txt",
						name, d.Args, d.Why)
				case !ok && !expectDiverge:
					t.Errorf("%s disagrees with the oracle on %q on this platform, where it was expected to agree", name, d.Args)
				}
			}
		})
	}
	for _, ex := range c.All() {
		_, exempt := oracleExempt[ex.Name]
		switch {
		case ex.Gradable() && !have[ex.Name] && !exempt:
			t.Errorf("%s has no oracle in %s; add one or list it in oracleExempt with a reason", ex.Name, oracleDir)
		case have[ex.Name] && exempt:
			t.Errorf("%s has an oracle and is also in oracleExempt; remove the entry", ex.Name)
		}
	}
	for name := range oracleDivergences {
		if !have[name] {
			t.Errorf("oracleDivergences lists %s, which has no oracle", name)
		}
	}
}

// runCase runs bin on one case and renders everything the grader compares:
// how it ended, its exit status and its output.
func runCase(t *testing.T, ex catalog.Exercise, bin string, c catalog.Case) string {
	t.Helper()
	r, err := sandbox.RunIn(context.Background(), t.TempDir(), bin, c.Args, c.Stdin,
		time.Duration(ex.Timeout())*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	switch {
	case r.TimedOut:
		return "(timed out)"
	case r.Signal != "":
		return "(killed by " + r.Signal + ")"
	case r.OutputTruncated:
		return "(output flood)"
	}
	return fmt.Sprintf("exit %d, %s", r.ExitCode, visible(r.Stdout))
}
