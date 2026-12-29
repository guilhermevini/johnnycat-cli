package cli

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
)

func execute(argv, env []string) error {
	c := exec.Command(argv[0], argv[1:]...)
	c.Env, c.Stdin, c.Stdout, c.Stderr = env, os.Stdin, os.Stdout, os.Stderr
	signal.Ignore(os.Interrupt) // Ctrl+C reaches the child through the console
	err := c.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return exitCode(ee.ExitCode())
	}
	return err
}

func shell(cmd string) []string { return []string{"cmd", "/C", cmd} }
