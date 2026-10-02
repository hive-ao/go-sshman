// @author Seok Kyun. Choi.
// @since 2026-05-30
package main

import (
	"os"

	"github.com/hive-ao/go-sshman/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
