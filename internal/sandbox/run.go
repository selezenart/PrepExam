// Package sandbox runs candidate binaries under a time limit.
//
// The timeout is enforced here in Go rather than by shelling out to
// timeout(1), which macOS does not ship.
package sandbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Result is the observable outcome of one run.
type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Signal   string // e.g. "SIGSEGV"; empty when the process exited normally
	TimedOut bool
	// OutputTruncated means the program wrote more than MaxOutput to stdout
	// or stderr and was stopped; Stdout and Stderr hold only the first part.
	OutputTruncated bool
}

// MaxOutput is how much a run may write to stdout, and separately to stderr,
// before it is stopped. No exercise needs more than a few kilobytes; the cap
// keeps a candidate stuck printing in a loop from filling the trainer's memory
// within the time limit.
const MaxOutput = 1 << 20

// waitDelay bounds how long Run waits for output pipes to close once the
// candidate's process is gone. A grandchild that left the process group can
// otherwise hold the pipes open, and Run, forever.
const waitDelay = 500 * time.Millisecond

// Run executes bin with args, feeding it stdin, and gives up after timeout.
// It runs in the caller's working directory; RunIn chooses one.
func Run(ctx context.Context, bin string, args []string, stdin string, timeout time.Duration) (Result, error) {
	return RunIn(ctx, "", bin, args, stdin, timeout)
}

// RunIn executes bin in dir with args, feeding it stdin, and gives up after
// timeout. An empty dir means the caller's working directory.
//
// The child is put in its own process group so that on timeout the whole
// group can be killed: a candidate program that forks must not leave work
// running after its attempt is over.
//
// A non-nil error means the run could not be performed at all, or ctx was
// cancelled before it finished. A program that crashes, is killed, or runs out
// of time is a successful Run with that outcome recorded in the Result.
func RunIn(ctx context.Context, dir, bin string, args []string, stdin string, timeout time.Duration) (Result, error) {
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Stdin = strings.NewReader(stdin)
	cmd.WaitDelay = waitDelay

	overflow := make(chan struct{})
	var once sync.Once
	signalOverflow := func() { once.Do(func() { close(overflow) }) }
	stdout := &cappedBuffer{limit: MaxOutput, onOverflow: signalOverflow}
	stderr := &cappedBuffer{limit: MaxOutput, onOverflow: signalOverflow}
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	if err := cmd.Start(); err != nil {
		return Result{}, fmt.Errorf("starting binary %s: %w", bin, err)
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	killGroup := func() {
		// Negating the pid addresses the whole process group.
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}

	var result Result
	select {
	case err := <-done:
		result = describe(err)
	case <-overflow:
		killGroup()
		<-done
		result = Result{ExitCode: -1}
	case <-runCtx.Done():
		killGroup()
		<-done
		if err := ctx.Err(); err != nil {
			// The caller gave up, not the candidate's code.
			return Result{}, err
		}
		result = Result{TimedOut: true, ExitCode: -1}
	}

	result.Stdout = stdout.String()
	result.Stderr = stderr.String()
	result.OutputTruncated = stdout.truncated() || stderr.truncated()
	return result, nil
}

// cappedBuffer keeps at most limit bytes and reports when more arrive. It keeps
// accepting writes, discarding them, so the writer is not blocked while the
// process group is being killed.
type cappedBuffer struct {
	mu         sync.Mutex
	buf        bytes.Buffer
	limit      int
	over       bool
	onOverflow func()
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if room := c.limit - c.buf.Len(); room < len(p) {
		if room > 0 {
			c.buf.Write(p[:room])
		}
		if !c.over {
			c.over = true
			c.onOverflow()
		}
		return len(p), nil
	}
	return c.buf.Write(p)
}

func (c *cappedBuffer) String() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.buf.String()
}

func (c *cappedBuffer) truncated() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.over
}

// describe turns the error from cmd.Wait into an exit code and signal name.
func describe(err error) Result {
	if err == nil {
		return Result{ExitCode: 0}
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return Result{ExitCode: -1}
	}
	status, ok := exitErr.Sys().(syscall.WaitStatus)
	if !ok {
		return Result{ExitCode: exitErr.ExitCode()}
	}
	if status.Signaled() {
		return Result{ExitCode: -1, Signal: signalName(status.Signal())}
	}
	return Result{ExitCode: status.ExitStatus()}
}

// signalName renders a signal the way a candidate would recognise it.
func signalName(sig syscall.Signal) string {
	switch sig {
	case syscall.SIGSEGV:
		return "SIGSEGV"
	case syscall.SIGABRT:
		return "SIGABRT"
	case syscall.SIGBUS:
		return "SIGBUS"
	case syscall.SIGFPE:
		return "SIGFPE"
	case syscall.SIGKILL:
		return "SIGKILL"
	default:
		return sig.String()
	}
}
