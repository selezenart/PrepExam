package grader

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"exam02/internal/catalog"
	"exam02/internal/sandbox"
)

// The tests in this file and its siblings (oracle_test.go,
// submissions_test.go) exist because the grader's oracle is the reference
// solution: TestEveryReferenceSolutionPasses proves a reference agrees with
// itself, and TestMutatedReferencesFail proves the cases tell a reference
// from a near copy of it, but neither can see a bug the reference and a
// candidate share. These check the references against something else — the
// upstream subject's own examples, independent implementations, and real
// mistakes candidates make.

// subjectExample is one "$> ./name args | cat -e" example from a subject,
// with the output the subject says it prints.
type subjectExample struct {
	Line   string // the command as the subject writes it, for messages
	Args   []string
	Stdout string
}

// subjectExampleExceptions lists examples whose upstream text is known not to
// describe what the program prints, keyed by exercise and then by the command
// line exactly as it appears in subject.md. Each entry says why; an example
// listed here that the reference reproduces is reported, so the list cannot
// go stale.
var subjectExampleExceptions = map[string]map[string]string{}

// withoutCatEExamples lists program exercises whose subject shows no example
// piped through cat -e, so this test has nothing exact to check. Each is
// covered instead by an independent oracle in testdata/oracles.
var withoutCatEExamples = map[string]bool{
	"fizzbuzz": true, // the subject prints its 100 lines bare
}

// parseSubjectExamples extracts every example piped through cat -e. Only
// those are used: cat -e marks each line end with $, so the expected output,
// trailing spaces and final newline included, is unambiguous. An example
// without it cannot tell "abc" from "abc " or a missing final newline, and is
// skipped.
func parseSubjectExamples(name, subject string) ([]subjectExample, error) {
	var out []subjectExample
	lines := strings.Split(subject, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], " \t\r")
		cmd, ok := strings.CutPrefix(line, "$>")
		if !ok {
			continue
		}
		cmd = strings.TrimSpace(cmd)
		prog, rest, _ := strings.Cut(cmd, " ")
		if prog != "./"+name {
			continue // a bare "$>" prompt, or a command that runs something else
		}
		argText, pipe, piped := cutUnquoted(rest, '|')
		if !piped || strings.TrimSpace(pipe) != "cat -e" {
			continue
		}
		args, err := shellWords(argText)
		if err != nil {
			return nil, fmt.Errorf("%q: %w", line, err)
		}
		var b strings.Builder
		for i+1 < len(lines) {
			next := strings.TrimRight(lines[i+1], "\r")
			if strings.HasPrefix(next, "$>") || strings.HasPrefix(next, "```") {
				break
			}
			i++
			if strings.TrimSpace(next) == "" {
				continue // spacing between examples; cat -e shows a real empty line as "$"
			}
			body, ok := strings.CutSuffix(next, "$")
			if !ok {
				return nil, fmt.Errorf("%q: output line %q does not end in $", line, next)
			}
			b.WriteString(body)
			b.WriteByte('\n')
		}
		out = append(out, subjectExample{Line: line, Args: args, Stdout: b.String()})
	}
	return out, nil
}

// cutUnquoted splits s at the first sep that is not inside quotes.
func cutUnquoted(s string, sep byte) (before, after string, found bool) {
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0 && c == quote:
			quote = 0
		case quote == '"' && c == '\\':
			i++
		case quote != 0:
		case c == '\\':
			i++
		case c == '"' || c == '\'':
			quote = c
		case c == sep:
			return s[:i], s[i+1:], true
		}
	}
	return s, "", false
}

// shellWords splits s the way sh would for the quoting the subjects use:
// double quotes, single quotes and backslashes, with no expansion.
func shellWords(s string) ([]string, error) {
	words := []string{}
	var cur strings.Builder
	inWord := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == ' ' || c == '\t':
			if inWord {
				words = append(words, cur.String())
				cur.Reset()
				inWord = false
			}
		case c == '\'':
			end := strings.IndexByte(s[i+1:], '\'')
			if end < 0 {
				return nil, fmt.Errorf("unterminated single quote")
			}
			cur.WriteString(s[i+1 : i+1+end])
			i += end + 1
			inWord = true
		case c == '"':
			i++
			for ; i < len(s) && s[i] != '"'; i++ {
				if s[i] == '\\' && i+1 < len(s) && strings.IndexByte("\"\\$`", s[i+1]) >= 0 {
					i++
				}
				cur.WriteByte(s[i])
			}
			if i >= len(s) {
				return nil, fmt.Errorf("unterminated double quote")
			}
			inWord = true
		case c == '\\' && i+1 < len(s):
			i++
			cur.WriteByte(s[i])
			inWord = true
		default:
			cur.WriteByte(c)
			inWord = true
		}
	}
	if inWord {
		words = append(words, cur.String())
	}
	return words, nil
}

func TestShellWords(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{``, []string{}},
		{`a b`, []string{"a", "b"}},
		{`"a b"  c`, []string{"a b", "c"}},
		{`""`, []string{""}},
		{`'it''s'`, []string{"its"}},
		{`"say \"hi\""`, []string{`say "hi"`}},
		{`"Isn't it"`, []string{"Isn't it"}},
		{`a\ b`, []string{"a b"}},
		{`"*" 3`, []string{"*", "3"}},
	}
	for _, tt := range tests {
		got, err := shellWords(tt.in)
		if err != nil {
			t.Errorf("shellWords(%q) error = %v", tt.in, err)
			continue
		}
		if strings.Join(got, "\x00") != strings.Join(tt.want, "\x00") || len(got) != len(tt.want) {
			t.Errorf("shellWords(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestParseSubjectExamples(t *testing.T) {
	subject := "Examples:\n\n" +
		"$> ./prog \"a | b\" c | cat -e\n" +
		"a | b$\n" +
		"$\n" +
		"$>./prog x\n" +
		"not piped, skipped\n" +
		"$> ./prog | cat -e\n" +
		"$\n" +
		"$>\n" +
		"```\n"
	got, err := parseSubjectExamples("prog", subject)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d examples, want 2: %+v", len(got), got)
	}
	if strings.Join(got[0].Args, ",") != "a | b,c" || got[0].Stdout != "a | b\n\n" {
		t.Errorf("first example = %+v", got[0])
	}
	if len(got[1].Args) != 0 || got[1].Stdout != "\n" {
		t.Errorf("second example = %+v", got[1])
	}
}

// buildReference compiles an exercise's reference solution, with its driver
// when it has one, and returns the binary's path.
func buildReference(t *testing.T, ex catalog.Exercise) string {
	t.Helper()
	return buildWith(t, ex, ex.Reference)
}

// buildWith compiles src in place of the exercise's reference, linked with
// the exercise's driver when it has one, with the flags candidates get.
func buildWith(t *testing.T, ex catalog.Exercise, src string) string {
	t.Helper()
	g := New()
	ctx := context.Background()
	work := t.TempDir()
	if ex.Header != "" {
		if err := os.WriteFile(filepath.Join(work, ex.Header), []byte(ex.HeaderContent), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{"impl.c": src}
	if ex.Kind == catalog.KindFunction {
		files["driver.c"] = ex.Driver
	}
	var objs []string
	for name, body := range files {
		path := filepath.Join(work, name)
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		obj := strings.TrimSuffix(path, ".c") + ".o"
		if out, err := g.compile(ctx, path, obj, work); err != nil {
			t.Fatalf("compiling %s for %s: %v\n%s", name, ex.Name, err, out)
		}
		objs = append(objs, obj)
	}
	bin := filepath.Join(work, "bin")
	if out, err := g.link(ctx, objs, bin); err != nil {
		t.Fatalf("linking %s: %v\n%s", ex.Name, err, out)
	}
	return bin
}

// TestReferencesReproduceSubjectExamples checks every reference against the
// examples in its own subject: text written upstream, independently of the
// reference, and the closest thing to the Moulinette's expectations this
// project has.
func TestReferencesReproduceSubjectExamples(t *testing.T) {
	requireCC(t)
	c, err := catalog.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, ex := range c.All() {
		if ex.Kind != catalog.KindProgram {
			continue // function subjects show prototypes, not runs
		}
		examples, err := parseSubjectExamples(ex.Name, ex.Subject)
		if err != nil {
			t.Errorf("%s: %v", ex.Name, err)
			continue
		}
		if len(examples) == 0 && withoutCatEExamples[ex.Name] {
			continue
		}
		if len(examples) > 0 && withoutCatEExamples[ex.Name] {
			t.Errorf("%s is listed in withoutCatEExamples but its subject has %d; remove the entry", ex.Name, len(examples))
		}
		if len(examples) == 0 {
			t.Errorf("%s: no \"| cat -e\" examples found in subject.md; the parser may have missed a format", ex.Name)
			continue
		}
		total += len(examples)
		t.Run(ex.Name, func(t *testing.T) {
			t.Parallel()
			bin := buildReference(t, ex)
			exceptions := subjectExampleExceptions[ex.Name]
			for _, e := range examples {
				r, err := sandbox.RunIn(context.Background(), t.TempDir(), bin, e.Args, "", 5*time.Second)
				if err != nil {
					t.Fatal(err)
				}
				matches := r.Stdout == e.Stdout && r.Signal == "" && !r.TimedOut
				reason, excused := exceptions[e.Line]
				switch {
				case !matches && !excused:
					t.Errorf("the reference disagrees with the subject\n%s\nsubject:   %s\nreference: %s",
						e.Line, visible(e.Stdout), visible(r.Stdout))
				case matches && excused:
					t.Errorf("%s is listed as an exception (%s) but the reference reproduces it; remove the entry", e.Line, reason)
				}
			}
		})
	}
	t.Logf("checked %d subject examples", total)
	if total < 90 {
		t.Errorf("only %d subject examples were checked; the parser is probably missing most of them", total)
	}
}
