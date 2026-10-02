// @author Seok Kyun. Choi.
// @since 2026-09-07

// Package cliutil holds helpers shared across CLI subcommand packages
// (foreground SSH execution, hidden password prompts).
package cliutil

import (
	"fmt"
	"os"
	"os/exec"

	"golang.org/x/term"

	"github.com/hive-ao/go-sshman/internal/sshrun"
)

// RunForeground runs cmdName/args attached to the current process's stdio
// (so password/passphrase prompts and the SSH session itself work normally),
// applying a stored password via sshpass when one is found for pwKey.
// Returns a warning to surface (e.g. sshpass missing) and the run error.
func RunForeground(cmdName string, args []string, pwKey string) (warning string, err error) {
	finalCmd, finalArgs, env, warning := sshrun.ApplyPassword(cmdName, args, pwKey)

	cmd := exec.Command(finalCmd, finalArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	return warning, cmd.Run()
}

// PromptPassword reads a password from the terminal without echoing input.
func PromptPassword(prompt string) (string, error) {
	fmt.Fprint(os.Stderr, prompt)
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
