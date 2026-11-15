// Package workspace prepares the directory a candidate writes their answer in.
//
// The layout mirrors the real exam: rendu/<exercise>/<file>.c under the
// working directory.
package workspace

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"exam02/internal/catalog"
)

// Prepare creates the exercise's directory and seeds its source file, and
// returns the path to that file.
//
// An existing file is left exactly as it is. Re-entering an exercise must
// never destroy work, so seeding only ever happens once.
func Prepare(root string, ex catalog.Exercise) (string, error) {
	dir := filepath.Join(root, "rendu", ex.Name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("creating %s: %w", dir, err)
	}

	if ex.Header != "" {
		if err := createOnce(filepath.Join(dir, ex.Header), ex.HeaderContent); err != nil {
			return "", fmt.Errorf("writing %s: %w", ex.Header, err)
		}
	}

	path := filepath.Join(dir, ex.ExpectedFile)
	if err := createOnce(path, stub(ex)); err != nil {
		return "", fmt.Errorf("writing %s: %w", ex.ExpectedFile, err)
	}
	return path, nil
}

// createOnce writes content to a new file at path, and does nothing if a file
// is already there. Creating with O_EXCL makes the check and the write one
// step, so no error from a separate existence check, and no other running
// copy, can lead to existing work being truncated.
func createOnce(path, content string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Untouched reports whether the file at path still holds exactly the stub
// Prepare seeded it with. Grading that is almost never what the candidate
// meant: far more often they wrote their answer in another copy of rendu/.
func Untouched(path string, ex catalog.Exercise) (bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	return string(b) == stub(ex), nil
}

// stub is the starting content of a fresh answer file: enough to compile
// against, never enough to be a hint.
func stub(ex catalog.Exercise) string {
	header := fmt.Sprintf("/* %s */\n\n", ex.Name)
	if ex.Kind == catalog.KindProgram {
		return header + "int main(int argc, char **argv)\n{\n\t(void)argc;\n\t(void)argv;\n\treturn (0);\n}\n"
	}
	if ex.Prototype == "" {
		return header
	}
	// Turn the declaration into an empty definition the candidate fills in.
	// The prototype itself is kept as a comment immediately above it, so the
	// exact signature the candidate was given still appears in the file.
	body := strings.TrimSuffix(ex.Prototype, ";")
	return header + "/* " + ex.Prototype + " */\n" + body + "\n{\n}\n"
}

// EditorCommand builds the command that opens path in the candidate's editor.
//
// $EDITOR is run through the shell, as git and most tools do, so a value with
// arguments or quotes ("code -w", "emacs -nw") works. Without $EDITOR, vim is
// used, or vi where vim is not installed.
func EditorCommand(path string) *exec.Cmd {
	editor := os.Getenv("EDITOR")
	if strings.TrimSpace(editor) == "" {
		editor = "vim"
		if _, err := exec.LookPath("vim"); err != nil {
			editor = "vi"
		}
	}
	cmd := exec.Command("/bin/sh", "-c", editor+` "$@"`, editor, path)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd
}
