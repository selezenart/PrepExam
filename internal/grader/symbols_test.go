package grader

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseNMOutput(t *testing.T) {
	// Linux nm prints bare names; macOS nm prefixes them with an underscore.
	out := "                 U memcpy\n" +
		"                 U printf\n" +
		"0000000000000000 T ft_strlen\n" +
		"                 U write\n"
	undefined, defined := parseNMOutput(out, "linux")
	wantU := []string{"memcpy", "printf", "write"}
	if !reflect.DeepEqual(undefined, wantU) {
		t.Errorf("undefined = %v, want %v", undefined, wantU)
	}
	wantD := []string{"ft_strlen"}
	if !reflect.DeepEqual(defined, wantD) {
		t.Errorf("defined = %v, want %v", defined, wantD)
	}
}

func TestParseNMOutputStripsDarwinUnderscore(t *testing.T) {
	// goos is passed explicitly as "darwin" so this exercises the stripping
	// path deterministically regardless of which platform the test binary
	// actually runs on.
	out := "                 U _printf\n0000000000000000 T _main\n"
	undefined, defined := parseNMOutput(out, "darwin")
	if !reflect.DeepEqual(undefined, []string{"printf"}) {
		t.Errorf("undefined = %v, want [printf]", undefined)
	}
	if !reflect.DeepEqual(defined, []string{"main"}) {
		t.Errorf("defined = %v, want [main]", defined)
	}
}

func TestForbiddenIgnoresDarwinCompilerEmittedSymbols(t *testing.T) {
	// Raw nm output as real darwin nm prints it: every C symbol carries the
	// Mach-O ABI's one extra leading underscore on top of its actual name.
	// __stack_chk_fail and __stack_chk_guard are C identifiers that already
	// have two leading underscores, so darwin nm shows three;
	// dyld_stub_binder has none, so darwin nm shows one; _Unwind_Resume has
	// one, so darwin nm shows two. printf, an ordinary libc call, also picks
	// up the one ABI underscore.
	out := "                 U _memcpy\n" +
		"                 U _memset\n" +
		"                 U ___stack_chk_fail\n" +
		"                 U ___stack_chk_guard\n" +
		"                 U _dyld_stub_binder\n" +
		"                 U __Unwind_Resume\n" +
		"                 U _printf\n" +
		"0000000000000000 T _ft_thing\n"
	undefined, _ := parseNMOutput(out, "darwin")

	// forbidden, not the exported Forbidden, so the check runs against
	// darwin's compiler-emitted set regardless of the real runtime.GOOS this
	// test binary happens to run under.
	got := forbidden(undefined, nil, "darwin")
	want := []string{"printf"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("forbidden() = %v, want %v; a darwin compilerEmitted entry is written in a form normalizeSymbol never produces", got, want)
	}
}

func TestForbiddenSubtractsAllowedAndBuiltins(t *testing.T) {
	undefined := []string{"printf", "write", "memcpy", "__stack_chk_fail"}
	got := Forbidden(undefined, []string{"write"})
	want := []string{"printf"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Forbidden() = %v, want %v", got, want)
	}
}

func TestForbiddenWithNothingAllowed(t *testing.T) {
	got := Forbidden([]string{"write"}, nil)
	if !reflect.DeepEqual(got, []string{"write"}) {
		t.Errorf("Forbidden() = %v, want [write]", got)
	}
}

func TestForbiddenAllowsACleanObject(t *testing.T) {
	if got := Forbidden([]string{"memcpy"}, nil); len(got) != 0 {
		t.Errorf("Forbidden() = %v, want empty: memcpy is compiler-emitted", got)
	}
}

func TestDefinesMain(t *testing.T) {
	if !DefinesMain([]string{"ft_strlen", "main"}) {
		t.Error("DefinesMain() = false, want true")
	}
	if DefinesMain([]string{"ft_strlen"}) {
		t.Error("DefinesMain() = true, want false")
	}
}

// compileFixture builds a C snippet and returns the object file path.
func compileFixture(t *testing.T, src string) string {
	t.Helper()
	if _, err := exec.LookPath("cc"); err != nil {
		t.Skip("cc not available")
	}
	dir := t.TempDir()
	cPath := filepath.Join(dir, "fixture.c")
	if err := os.WriteFile(cPath, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	oPath := filepath.Join(dir, "fixture.o")
	cmd := exec.Command("cc", "-Wall", "-Wextra", "-Werror", "-c", cPath, "-o", oPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compiling fixture: %v\n%s", err, out)
	}
	return oPath
}

func TestObjectSymbolsFindsPrintf(t *testing.T) {
	// A format with a conversion: gcc rewrites printf("x") as putchar('x')
	// even at -O0, and the object would then never reference printf.
	obj := compileFixture(t, `
#include <stdio.h>
int ft_thing(int n) { printf("%d", n); return 0; }
`)
	undefined, defined, err := objectSymbols(context.Background(), obj)
	if err != nil {
		t.Fatalf("objectSymbols() error = %v", err)
	}
	if got := Forbidden(undefined, []string{"write"}); !reflect.DeepEqual(got, []string{"printf"}) {
		t.Errorf("Forbidden() = %v, want [printf]", got)
	}
	if !contains(defined, "ft_thing") {
		t.Errorf("defined = %v, want it to contain ft_thing", defined)
	}
}

func TestObjectSymbolsToleratesCompilerEmittedMemcpy(t *testing.T) {
	// Assigning a large struct makes the compiler synthesise a memcpy the
	// candidate never wrote. Reporting that as a forbidden call would be a
	// false failure, so this must come back clean.
	obj := compileFixture(t, `
typedef struct { char buf[512]; } big_t;
big_t copy_it(big_t a) { big_t b = a; return b; }
`)
	undefined, _, err := objectSymbols(context.Background(), obj)
	if err != nil {
		t.Fatalf("objectSymbols() error = %v", err)
	}
	if got := Forbidden(undefined, nil); len(got) != 0 {
		t.Errorf("Forbidden() = %v, want empty; undefined was %v", got, undefined)
	}
}

func TestObjectSymbolsIgnoresRecursion(t *testing.T) {
	// A recursive call resolves inside the translation unit and never appears
	// as undefined, so no special case is needed for the exercise's own name.
	obj := compileFixture(t, `
int ft_list_size(void *p) { if (!p) return 0; return 1 + ft_list_size(*(void **)p); }
`)
	undefined, _, err := objectSymbols(context.Background(), obj)
	if err != nil {
		t.Fatalf("objectSymbols() error = %v", err)
	}
	if got := Forbidden(undefined, nil); len(got) != 0 {
		t.Errorf("Forbidden() = %v, want empty", got)
	}
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func TestParseNMOutputTreatsWeakReferencesAsUndefined(t *testing.T) {
	out := "                 w system\n" +
		"                 v some_object\n" +
		"0000000000000000 T ft_strlen\n"
	undefined, _ := parseNMOutput(out, "linux")
	want := []string{"some_object", "system"}
	if !reflect.DeepEqual(undefined, want) {
		t.Errorf("undefined = %v, want %v", undefined, want)
	}
}

func TestForbiddenAllowsPutcharAndPutsWhenPrintfIsAllowed(t *testing.T) {
	got := forbidden([]string{"printf", "putchar", "puts"}, []string{"printf"}, "linux")
	if len(got) != 0 {
		t.Errorf("forbidden() = %v, want empty", got)
	}
	got = forbidden([]string{"putchar"}, []string{"write"}, "linux")
	if !reflect.DeepEqual(got, []string{"putchar"}) {
		t.Errorf("forbidden() = %v, want [putchar]", got)
	}
}

func TestExplicitlyCalled(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		undefined []string
		allowed   []string
		want      []string
	}{
		{"explicit call", "void f(char *d, char *s){ memcpy(d, s, 4); }", []string{"memcpy"}, nil, []string{"memcpy"}},
		{"allowed", "void f(char *d, char *s){ memcpy(d, s, 4); }", []string{"memcpy"}, []string{"memcpy"}, nil},
		{"compiler emitted only", "void f(struct big *a, struct big *b){ *a = *b; }", []string{"memcpy"}, nil, nil},
		{"named in a comment", "/* memcpy would be easier */ void f(void){}", []string{"memcpy"}, nil, nil},
		{"named in a string", `const char *s = "memset";`, []string{"memset"}, nil, nil},
		{"longer identifier", "void ft_memcpy(void); void f(void){ ft_memcpy(); }", []string{"memcpy"}, nil, nil},
		{"not in the object", "void f(void){ memset(0, 0, 0); }", nil, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExplicitlyCalled(tt.src, tt.undefined, tt.allowed)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ExplicitlyCalled() = %v, want %v", got, tt.want)
			}
		})
	}
}
