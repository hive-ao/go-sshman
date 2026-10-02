// @author Seok Kyun. Choi.
// @since 2026-09-07

// Package sshrun builds the final command/args/env for running ssh with an
// optional auto-filled password, shared by the TUI (internal/ui) and the
// CLI (internal/cli) so both run SSH the same way.
package sshrun

import (
	"strings"

	"github.com/hive-ao/go-sshman/internal/keychain"
	"github.com/hive-ao/go-sshman/internal/sshpass"
)

// ApplyPassword looks up a stored password for pwKey and, when found and
// sshpass is installed, wraps cmdName/args to auto-fill it via SSHPASS.
// When a password is stored but sshpass is missing, the original command is
// returned unchanged along with a warning to surface to the user — the
// connection still proceeds with a manual password prompt.
func ApplyPassword(cmdName string, args []string, pwKey string) (finalCmd string, finalArgs, env []string, warning string) {
	pw, ok, _ := keychain.Get(pwKey)
	if !ok {
		return cmdName, args, nil, ""
	}
	if !sshpass.Available() {
		return cmdName, args, nil, "sshpass 미설치: 자동 입력 생략, 직접 입력하세요"
	}
	c, a, e := sshpass.Wrap(cmdName, args, pw)
	return c, a, e, ""
}

// WithDefaultSSHOption prepends "-o <option>" unless the key is already
// present in args.
func WithDefaultSSHOption(args []string, option string) []string {
	key := strings.ToLower(strings.SplitN(option, "=", 2)[0])
	for _, a := range args {
		if strings.Contains(strings.ToLower(a), key) {
			return args
		}
	}
	return append([]string{"-o", option}, args...)
}
