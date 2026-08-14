// @author Seok Kyun. Choi.
// @since 2026-08-14
package sshpass

import "os/exec"

// Available reports whether the sshpass binary is on PATH.
func Available() bool {
	_, err := exec.LookPath("sshpass")
	return err == nil
}

// Wrap rewrites cmdName/args to run through "sshpass -e <cmdName> <args...>",
// returning the extra environment variables to append to exec.Cmd.Env.
// The password is passed via SSHPASS (not "-p") so it does not show up in
// `ps` output.
func Wrap(cmdName string, args []string, password string) (newCmd string, newArgs []string, extraEnv []string) {
	wrapped := append([]string{"-e", cmdName}, args...)
	return "sshpass", wrapped, []string{"SSHPASS=" + password}
}
