package sandbox

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunCapturesStdout(t *testing.T) {
	got, err := Run(context.Background(), "/bin/echo", []string{"hello"}, "", time.Second)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if got.Stdout != "hello\n" {
		t.Errorf("Stdout = %q, want %q", got.Stdout, "hello\n")
	}
	if got.ExitCode != 0 {
		t.Errorf("ExitCode = %d, want 0", got.ExitCode)
	}
	if got.TimedOut {
		t.Error("TimedOut = true, want false")
	}
}

func TestRunCapturesExitCode(t *testing.T) {
	got, err := Run(context.Background(), "/bin/sh", []string{"-c", "exit 3"}, "", time.Second)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if got.ExitCode != 3 {
		t.Errorf("ExitCode = %d, want 3", got.ExitCode)
	}
}

func TestRunFeedsStdin(t *testing.T) {
	got, err := Run(context.Background(), "/bin/cat", nil, "piped\n", time.Second)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if got.Stdout != "piped\n" {
		t.Errorf("Stdout = %q, want %q", got.Stdout, "piped\n")
	}
}

func TestRunReportsSignal(t *testing.T) {
	got, err := Run(context.Background(), "/bin/sh", []string{"-c", "kill -SEGV $$"}, "", 2*time.Second)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if got.Signal != "SIGSEGV" {
		t.Errorf("Signal = %q, want %q", got.Signal, "SIGSEGV")
	}
}

func TestRunTimesOut(t *testing.T) {
	start := time.Now()
	got, err := Run(context.Background(), "/bin/sh", []string{"-c", "sleep 30"}, "", 200*time.Millisecond)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !got.TimedOut {
		t.Error("TimedOut = false, want true")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("Run() took %v, want it to give up promptly", elapsed)
	}
}

func TestRunTimeoutKillsGrandchildren(t *testing.T) {
	// A child that backgrounds work must not outlive the timeout. If the
	// process group is not killed, this Run blocks until the grandchild's
	// sleep finishes, well past the deadline.
	start := time.Now()
	got, err := Run(context.Background(), "/bin/sh",
		[]string{"-c", "sleep 30 & wait"}, "", 200*time.Millisecond)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !got.TimedOut {
		t.Error("TimedOut = false, want true")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("Run() took %v; the grandchild was not killed", elapsed)
	}
}

func TestRunMissingBinaryIsAnError(t *testing.T) {
	_, err := Run(context.Background(), "/nonexistent/binary", nil, "", time.Second)
	if err == nil {
		t.Fatal("Run() error = nil, want an error")
	}
	if !strings.Contains(err.Error(), "binary") {
		t.Logf("error was %v", err) // message content is not contractual
	}
}

func TestRunCapsOutput(t *testing.T) {
	start := time.Now()
	got, err := Run(context.Background(), "/usr/bin/yes", nil, "", 10*time.Second)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !got.OutputTruncated {
		t.Error("OutputTruncated = false, want true")
	}
	if got.TimedOut {
		t.Error("TimedOut = true; an output flood should be stopped before the timeout")
	}
	if len(got.Stdout) > MaxOutput {
		t.Errorf("len(Stdout) = %d, want at most %d", len(got.Stdout), MaxOutput)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("Run() took %v, want the flood stopped promptly", elapsed)
	}
}

func TestRunCallerCancellationIsAnError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()
	_, err := Run(ctx, "/bin/sh", []string{"-c", "sleep 30"}, "", 10*time.Second)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run() error = %v, want context.Canceled, not a timeout verdict", err)
	}
}

func TestRunEscapedGrandchildDoesNotHang(t *testing.T) {
	// A grandchild in its own session survives the group kill and keeps the
	// output pipe open. Run must still return shortly after its timeout.
	if _, err := os.Stat("/usr/bin/perl"); err != nil {
		t.Skip("perl not available to call setsid")
	}
	start := time.Now()
	got, err := Run(context.Background(), "/usr/bin/perl",
		[]string{"-e", "use POSIX; if (fork() == 0) { POSIX::setsid(); sleep 5; exit } sleep 30"},
		"", 200*time.Millisecond)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !got.TimedOut {
		t.Error("TimedOut = false, want true")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Errorf("Run() took %v; it waited on the escaped grandchild", elapsed)
	}
}

func TestRunInUsesDir(t *testing.T) {
	dir := t.TempDir()
	got, err := RunIn(context.Background(), dir, "/bin/sh", []string{"-c", "touch made_here"}, "", time.Second)
	if err != nil {
		t.Fatalf("RunIn() error = %v", err)
	}
	if got.ExitCode != 0 {
		t.Fatalf("ExitCode = %d, want 0", got.ExitCode)
	}
	if _, err := os.Stat(filepath.Join(dir, "made_here")); err != nil {
		t.Errorf("file was not created in dir: %v", err)
	}
}
