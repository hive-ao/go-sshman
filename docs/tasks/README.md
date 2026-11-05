# 작업 목록

## TUI

- [x] TUI 사용성 개선 — 에러 사유 노출·ctrl+k 확인·폼 반응형 너비·전체 키맵 도움말·필터 매칭 개수·죽은 코드 정리 ([파일](20260813-tui-usability-improvements.md))

## SSH 인증

- [x] SSH 비밀번호 자동 입력 (sshpass 연동) — OS 키체인 저장, macOS/Linux 지원, Windows는 별도 작업으로 보류 ([파일](20260814-sshpass-password-autofill.md))

## 에이전트·MCP

- [x] 에이전트 모드(`--agent`) + 허용 목록 ([20261105-agent-mode.md](20261105-agent-mode.md)) — MCP: `hive-ao/go-mcp-server` `services/sshman-mcp`

## CLI

- [x] CLI 직접 명령(비-TUI) 지원 — tunnel/host CRUD·시작/중지/접속을 서브커맨드로 노출 ([파일](20260907-cli-direct-commands.md))
