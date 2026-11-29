package grader

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"exam02/internal/catalog"
)

// submissionDir holds realistic candidate files, one directory per exercise.
// The first line of each says what the grader must make of it:
//
//	/* want: wrong output */          exactly this status
//	/* want: wrong output|crash */    any of these (undefined behaviour may go either way)
//	/* gap: <why it should fail> */   wrong per the subject, yet the current
//	                                  cases let it pass; asserted to pass, so
//	                                  that tightening the cases flags the entry
//
// Unlike TestMutatedReferencesFail, which edits one operator in a reference,
// these are the mistakes candidates really make, and the variations a correct
// answer really has: recursion, static helpers, CRLF line endings, a UTF-8
// byte-order mark, the 42 header comment.
const submissionDir = "testdata/submissions"

type submissionWant struct {
	statuses []Status
	gap      string
}

func parseSubmissionWant(src []byte) (submissionWant, bool) {
	src = bytes.TrimPrefix(src, []byte("\xef\xbb\xbf"))
	line, _, _ := strings.Cut(string(src), "\n")
	line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
	body, ok := strings.CutPrefix(line, "/*")
	if !ok {
		return submissionWant{}, false
	}
	body, ok = strings.CutSuffix(body, "*/")
	if !ok {
		return submissionWant{}, false
	}
	key, value, ok := strings.Cut(strings.TrimSpace(body), ":")
	value = strings.TrimSpace(value)
	if !ok || value == "" {
		return submissionWant{}, false
	}
	switch key {
	case "gap":
		return submissionWant{gap: value}, true
	case "want":
		var w submissionWant
		for _, s := range strings.Split(value, "|") {
			w.statuses = append(w.statuses, Status(strings.TrimSpace(s)))
		}
		return w, true
	}
	return submissionWant{}, false
}

var knownStatuses = map[Status]bool{
	StatusOK: true, StatusMissingFile: true, StatusCompileError: true, StatusForbidden: true,
	StatusUnexpectedMain: true, StatusWrongOutput: true, StatusCrash: true, StatusTimeout: true,
}

func TestRealisticSubmissions(t *testing.T) {
	requireCC(t)
	c, err := catalog.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(submissionDir, "*", "*.c"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 30 {
		t.Fatalf("found only %d submissions under %s", len(files), submissionDir)
	}
	g := New()
	for _, file := range files {
		exName := filepath.Base(filepath.Dir(file))
		ex, ok := c.ByName(exName)
		if !ok {
			t.Errorf("%s: no exercise named %s", file, exName)
			continue
		}
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		want, ok := parseSubmissionWant(src)
		if !ok {
			t.Errorf("%s: first line must be /* want: <status> */ or /* gap: <reason> */", file)
			continue
		}
		for _, s := range want.statuses {
			if !knownStatuses[s] {
				t.Errorf("%s: unknown status %q", file, s)
			}
		}
		name := exName + "/" + strings.TrimSuffix(filepath.Base(file), ".c")
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), ex.ExpectedFile)
			if err := os.WriteFile(path, src, 0o644); err != nil {
				t.Fatal(err)
			}
			v, err := g.Grade(context.Background(), ex, path)
			if err != nil {
				t.Fatalf("Grade() error = %v", err)
			}
			if want.gap != "" {
				if !v.Passed() {
					t.Errorf("this submission is marked as a gap in the cases (%s) but now fails with %s; change it to /* want: %s */",
						want.gap, v.Status, v.Status)
				}
				return
			}
			for _, s := range want.statuses {
				if v.Status == s {
					return
				}
			}
			t.Errorf("got %s (%s), want %s\n%s", v.Status, v.Summary, joinStatuses(want.statuses), v.Detail)
		})
	}
}

func joinStatuses(ss []Status) string {
	parts := make([]string, len(ss))
	for i, s := range ss {
		parts[i] = string(s)
	}
	return strings.Join(parts, " or ")
}

func TestParseSubmissionWant(t *testing.T) {
	tests := []struct {
		in   string
		ok   bool
		want submissionWant
	}{
		{"/* want: OK */\nint x;", true, submissionWant{statuses: []Status{StatusOK}}},
		{"\xef\xbb\xbf/* want: crash */\r\n", true, submissionWant{statuses: []Status{StatusCrash}}},
		{"/* want: wrong output|crash */", true, submissionWant{statuses: []Status{StatusWrongOutput, StatusCrash}}},
		{"/* gap: no tab case */", true, submissionWant{gap: "no tab case"}},
		{"/* want: */", false, submissionWant{}},
		{"// want: OK", false, submissionWant{}},
		{"int main(void);", false, submissionWant{}},
	}
	for _, tt := range tests {
		got, ok := parseSubmissionWant([]byte(tt.in))
		if ok != tt.ok || got.gap != tt.want.gap || joinStatuses(got.statuses) != joinStatuses(tt.want.statuses) {
			t.Errorf("parseSubmissionWant(%q) = %+v, %v; want %+v, %v", tt.in, got, ok, tt.want, tt.ok)
		}
	}
}
