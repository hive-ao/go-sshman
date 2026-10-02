// @author Seok Kyun. Choi.
// @since 2026-09-07
package cli

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-sshman/internal/cli/clictx"
	"github.com/hive-ao/go-sshman/internal/tunnel"
	"github.com/hive-ao/go-sshman/internal/ui"
)

// runTUI starts the bubbletea program. It is the default action for the
// root command (bare "sshman") and for the explicit "sshman tui" alias —
// see docs/design.md "CLI ↔ TUI 관계" for why bare invocation stays TUI
// instead of printing help like every other subcommand tree.
func runTUI(ctx *clictx.Context) error {
	// 이전 세션의 잔여 소켓 정리 (비정상 종료 대비). CLI 서브커맨드에서는
	// 호출하지 않는다 — 실행 중인 다른 터널까지 끊어버리기 때문이다.
	tunnel.CleanupAllSockets()

	p := tea.NewProgram(
		ui.NewModel(ctx.Store, ctx.Mgr),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	_, err := p.Run()

	// q 키, ctrl+c 어느 경로든 bubbletea 정상 종료 후 터널 전체 중지
	ctx.Mgr.StopAll()

	if err != nil {
		fmt.Fprintf(os.Stderr, "오류: %v\n", err)
		return err
	}
	return nil
}

func newTUICmd(ctx *clictx.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "tui",
		Short: "TUI 실행 (인자 없이 sshman만 실행한 것과 동일)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runTUI(ctx)
		},
	}
}
