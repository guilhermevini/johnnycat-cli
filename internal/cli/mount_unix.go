//go:build unix

package cli

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

const canMount = true

// runMounted runs the command with text served through a named pipe at path.
// A pipe keeps the content off the disk: it only exists in memory while someone
// reads it. This process stays alive to serve the pipe and to remove it at the
// end, so here the command is a child and signals are passed on to it.
func (a *app) runMounted(argv, env []string, path, text string) error {
	sigs := make(chan os.Signal, 4)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	defer signal.Stop(sigs)
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		return err
	}
	stop, stopped := make(chan struct{}), make(chan struct{})
	go serve(path, text, stop, stopped)
	defer func() {
		close(stop)
		// The writer may be waiting for a reader: be one, so that it wakes up and leaves.
		if r, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0); err == nil {
			<-stopped
			r.Close()
		}
		os.Remove(path)
	}()

	c := exec.Command(argv[0], argv[1:]...)
	c.Env, c.Stdin, c.Stdout, c.Stderr = env, os.Stdin, a.out, a.err
	if err := c.Start(); err != nil {
		return err
	}
	go func() {
		for s := range sigs {
			// At a terminal, Ctrl+C already reaches the command, which is in the same group.
			if s == syscall.SIGINT && a.interactive() {
				continue
			}
			c.Process.Signal(s)
		}
	}()
	err := c.Wait()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			return exitCode(128 + int(ws.Signal()))
		}
		return exitCode(ee.ExitCode())
	}
	return err
}

// serve hands the content to each reader that opens the pipe, for as long as the command runs.
func serve(path, text string, stop <-chan struct{}, stopped chan<- struct{}) {
	defer close(stopped)
	for {
		select {
		case <-stop:
			return
		default:
		}
		f, err := os.OpenFile(path, os.O_WRONLY, 0) // waits for a reader
		if err != nil {
			return
		}
		select {
		case <-stop:
			f.Close()
			return
		default:
		}
		io.WriteString(f, text)
		f.Close()
		// The reader has to see the end of the file before the pipe is offered again.
		time.Sleep(50 * time.Millisecond)
	}
}
