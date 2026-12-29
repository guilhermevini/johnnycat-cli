//go:build unix

package cli

import (
	"os/exec"
	"syscall"
)

// execute replaces this process with the command. Signals, terminal and exit
// code become directly those of the program.
func execute(argv, env []string) error {
	path, err := exec.LookPath(argv[0])
	if err != nil {
		return err
	}
	return syscall.Exec(path, argv, env)
}

func shell(cmd string) []string { return []string{"/bin/sh", "-c", cmd} }
