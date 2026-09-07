// @author Seok Kyun. Choi.
// @since 2026-09-07

// Package browser opens URLs in the OS default browser, shared by the TUI
// (internal/ui) and the CLI (internal/cli).
package browser

import (
	"os/exec"
	"runtime"
)

// Open launches the OS default handler for url.
func Open(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}
