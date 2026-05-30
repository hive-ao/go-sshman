// @author Seok Kyun. Choi.
// @since 2026-05-30
package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"

	"sshman/internal/config"
	"sshman/internal/tunnel"
	"sshman/internal/ui"
)

func main() {
	storePath := os.Getenv("SSHMAN_CONFIG")
	sshCfgPath := os.Getenv("SSHMAN_SSH_CONFIG")

	store, err := config.LoadStore(storePath, sshCfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "설정 로드 실패: %v\n", err)
		log.Fatal(err)
	}

	// 이전 세션의 잔여 소켓 정리 (비정상 종료 대비)
	tunnel.CleanupAllSockets()

	mgr := tunnel.NewManager()

	// SIGINT / SIGTERM 수신 시 터널을 모두 종료하고 나서 exit
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		mgr.StopAll()
		os.Exit(0)
	}()

	p := tea.NewProgram(
		ui.NewModel(store, mgr),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "오류: %v\n", err)
		log.Fatal(err)
	}

	// 정상 종료(q 키) 시에도 보장
	mgr.StopAll()
}
