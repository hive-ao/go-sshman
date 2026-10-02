// @author Seok Kyun. Choi.
// @since 2026-09-07
package tunnelcmd

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-sshman/internal/cli/clictx"
	"github.com/hive-ao/go-sshman/internal/output"
	"github.com/hive-ao/go-sshman/internal/tunnel"
)

// tunnelRow is one row of "tunnel list" output (human table or JSON).
type tunnelRow struct {
	Env     string   `json:"env"`
	Name    string   `json:"name"`
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Status  string   `json:"status"`
}

type tunnelTable []tunnelRow

func (t tunnelTable) Header() []string { return []string{"ENV", "NAME", "STATUS", "COMMAND"} }

func (t tunnelTable) Rows() [][]string {
	rows := make([][]string, len(t))
	for i, r := range t {
		full := strings.TrimSpace(r.Command + " " + strings.Join(r.Args, " "))
		rows[i] = []string{r.Env, r.Name, r.Status, full}
	}
	return rows
}

func newListCmd(ctx *clictx.Context) *cobra.Command {
	var env, format string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "터널 목록 조회",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			f, err := output.ParseFormat(format)
			if err != nil {
				return err
			}
			rows := tunnelTable{}
			for _, t := range ctx.Store.Tunnels {
				if env != "" && t.Env != env {
					continue
				}
				entry := tunnel.Entry{Env: t.Env, Name: t.Name, Command: t.Command, Args: t.Args}
				proc := ctx.Mgr.GetOrCreate(entry)
				status := "Stopped"
				if tunnel.SocketAlive(proc.SocketPath()) {
					status = "Running"
				}
				rows = append(rows, tunnelRow{Env: t.Env, Name: t.Name, Command: t.Command, Args: t.Args, Status: status})
			}
			return output.Write(cmd.OutOrStdout(), f, rows)
		},
	}
	cmd.Flags().StringVar(&env, "env", "", "환경 필터")
	cmd.Flags().StringVarP(&format, "output", "o", "human", "출력 포맷 (human|json)")
	return cmd
}
