//go:build unix

package cli

import (
	"os/exec"
	"syscall"
)

// execute substitui este processo pelo comando. Sinais, terminal e código de
// saída passam a ser diretamente os do programa.
func execute(argv, env []string) error {
	path, err := exec.LookPath(argv[0])
	if err != nil {
		return err
	}
	return syscall.Exec(path, argv, env)
}

func shell(cmd string) []string { return []string{"/bin/sh", "-c", cmd} }
