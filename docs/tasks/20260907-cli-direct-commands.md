# CLI 직접 명령(비-TUI) 지원

## 배경

사용자가 "tui가 아닌 직접 명령도 가능한가?"를 물었고, 확인 결과 TUI 전용(`cmd/main.go`가 인자 파싱 없이 바로 bubbletea를 실행)임을 확인했다. 이어서 "전부다 되어야해" — TUI가 제공하는 모든 조작(터널 시작/중지/추가/수정/삭제/브라우저 열기, 호스트 접속/추가/수정/삭제)을 셸에서 직접 호출 가능한 CLI 서브커맨드로도 제공해야 한다.

## 결정 사항 (사용자 확인, 2026-09-07)

| 질문 | 결정 |
|---|---|
| 인자 없이 `sshman`만 실행 시 동작 | **TUI 그대로 실행.** `~/.claude/guidelines/go-cli.md`의 "루트 커맨드는 인자 없으면 도움말만 출력" 원칙에 대한 명시적 예외 — 기존 사용 습관 유지가 우선이라는 사용자 판단. `sshman tui`로도 동일하게 호출 가능하게 해 예외를 명확히 문서화한다. |
| CLI 출력 포맷 | **텍스트 + JSON.** `list` 계열 커맨드에 `--output human\|json` 제공. `internal/output` 포맷터 패키지를 처음부터 구축한다. |

## 범위

### 공개 심볼 — 신규 패키지/명령

| 추가할 함수/커맨드 | 시그니처 | 용도 |
|---|---|---|
| `cli.Execute` | `func() int` | 루트 커맨드 실행 + 종료 코드 반환. `main.go`가 호출하는 유일한 진입점 |
| `sshman tui` | 서브커맨드 | TUI 명시적 실행 (무인자 `sshman`과 동일 동작) |
| `sshman tunnel list` | `--env, --output` | 터널 목록 (실행 여부는 소켓 프로브로 판단) |
| `sshman tunnel start <name>` | `--env` | 터널 시작. 대화형(-N 없음) 터널은 즉시 접속으로 동작(TUI의 enter/space와 동일 분기) |
| `sshman tunnel stop <name>` | `--env`, `--all` | 터널 중지. `--all`은 전체 |
| `sshman tunnel add <name> -- <ssh-args...>` | `--env, --command, --ask-password` | 터널 추가 |
| `sshman tunnel edit <name> [-- <ssh-args...>]` | `--env, --new-env, --new-name, --command, --ask-password` | 터널 수정 (미지정 필드는 유지) |
| `sshman tunnel rm <name>` | `--env` | 터널 삭제 (키체인 비밀번호도 함께 정리) |
| `sshman tunnel open <name>` | `--env` | 실행 중인 포트 포워딩 터널을 브라우저로 열기 |
| `sshman host list` | `--env, --output` | 호스트 목록 |
| `sshman host connect <name>` | `--env` | SSH 접속 (`ssh <env>-<name>` alias) |
| `sshman host add <name>` | `--env, --hostname, --user, --port, --proxy-jump, --identity-file, --ask-password` | 호스트 추가 |
| `sshman host edit <name>` | `--env, --new-env, --new-name, --hostname, --user, --port, --proxy-jump, --identity-file, --ask-password` | 호스트 수정 |
| `sshman host rm <name>` | `--env` | 호스트 삭제 |
| `sshman config export-ssh` | (없음) | `~/.ssh/config` 명시적 재생성 (TUI `ctrl+e`와 동일) |

### 공유 로직 리팩터링 — TUI/CLI 양쪽에서 재사용

같은 개념(비밀번호 자동 입력, 브라우저 열기, 비밀번호 키 이전)을 TUI와 CLI 두 곳에 각자 구현하면 곧 어긋나므로 UI 계층에서 분리한다.

| 이동 대상 | 현재 위치 | 새 위치 |
|---|---|---|
| `applyPassword`, `withDefaultSSHOption` | `internal/ui/model.go` (비공개 함수) | `internal/sshrun` (신규 패키지, `ApplyPassword`/`WithDefaultSSHOption`로 공개) |
| `savePassword`(비밀번호 키 이전 로직) | `internal/ui/model.go` (비공개 함수) | `internal/keychain.SaveWithMigration` (공개 함수 추가) |
| 브라우저 열기 OS 분기 | `internal/ui/model.go`의 `openBrowser` 내부 | `internal/browser` (신규 패키지, `Open(url string) error`) |

`internal/ui`는 이 세 패키지를 호출하도록 수정하고, `internal/cli`도 동일 패키지를 호출한다 — 의존 방향은 `ui`/`cli` → `sshrun`/`browser`/`keychain`으로 기존 "상위→하위" 원칙(`go.md`)을 그대로 따른다.

## 설계

```
cmd/main.go              os.Exit(cli.Execute())  — 진입점만 남긴다

internal/cli/
  root.go                NewRootCmd(), Execute() int — 도메인 서브커맨드 연결
  tui.go                 runTUI(ctx) — 기존 main.go의 TUI 실행부 이전 (CleanupAllSockets 포함)
  clictx/
    clictx.go            Context{Store, Mgr} — PersistentPreRunE에서 1회 로드
  cliutil/
    cliutil.go           RunForeground (foreground exec + 비밀번호 자동입력), PromptPassword (echo 없는 입력)
  tunnelcmd/              tunnel 서브커맨드 (list/start/stop/add/edit/rm/open, 동사당 파일)
  hostcmd/                host 서브커맨드 (list/connect/add/edit/rm, 동사당 파일)
  configcmd/              config export-ssh

internal/sshrun/          ApplyPassword, WithDefaultSSHOption (ui/cli 공용)
internal/browser/         Open(url) — OS별 브라우저 실행 (ui/cli 공용)
internal/output/          Format(human|json), Tabler, Write() — list류 출력 공용 포맷터
```

### CLI 실행 모델 — 상태 비공유 전제

CLI는 명령마다 새 프로세스로 뜬다. TUI처럼 `tunnel.Manager`에 상태(`status`/`startedAt`/재배정 포트)가 메모리에 남아있지 않으므로, 매 호출마다 **SSH ControlMaster 소켓 파일의 생존 여부(`tunnel.SocketAlive`)로만 실행 상태를 판단**한다. `tunnel list`의 uptime은 항상 `-`로 표시한다(과거 시작 시각을 알 방법이 없음).

`tunnel.CleanupAllSockets()`(잔여 소켓 정리)는 **TUI 실행 경로(`runTUI`)에서만** 호출한다. 모든 CLI 서브커맨드의 `PersistentPreRunE`에서 실행하면 `tunnel list` 한 번에 사용자가 띄워둔 다른 모든 터널이 강제 종료되는 사고가 난다 — 세션 시작(TUI 진입) 시점에만 의미 있는 정리다.

### 알려진 제약 (CLI 전용)

- **`tunnel open`은 포트 재배정 정보를 모른다.** 재배정(`PatchPortConflicts`)은 그 터널을 **시작한 프로세스의 메모리에만** 남는다. 다른 CLI 호출(`tunnel open`)이나 TUI에서 조회하면 원래 포트로 URL을 연다 — 시작 시 충돌이 없었던 경우에만 정확하다. TUI 세션 내부에서 시작→열기를 모두 하면 문제 없다.
- **`--` 뒤의 SSH 인자는 그대로 저장된다.** `tunnel add`/`edit`에서 `--`로 구분해 pflag가 플래그로 해석하지 않게 한다 (예: `-N`, `-L 18200:...`).
- **비밀번호는 `--ask-password` 플래그로만 입력받는다.** 값 자체를 플래그 인자로 받지 않는다(쉘 히스토리 노출 방지) — `golang.org/x/term.ReadPassword`로 에코 없이 입력.

## 진행 상태

- [x] 계획 수립 및 사용자 확인
- [x] 공유 로직 분리: `internal/sshrun`, `internal/browser`, `keychain.SaveWithMigration`
- [x] `internal/output` 포맷터
- [x] `internal/cli` (root, clictx, cliutil, tui)
- [x] `internal/cli/tunnelcmd`
- [x] `internal/cli/hostcmd`
- [x] `internal/cli/configcmd`
- [x] `cmd/main.go` 축소
- [x] `go build ./... && go vet ./... && go test ./...`
- [x] 실제 바이너리로 수동 검증 (list/start/stop/add/edit/rm/open, host 동일, config export-ssh — 임시 `SSHMAN_CONFIG`/`SSHMAN_SSH_CONFIG`로 격리. `tunnel start`/`host connect`의 실제 SSH 접속 자체는 네트워크·자격증명이 필요해 수동 검증 범위에서 제외, `sshrun.ApplyPassword`/`cliutil.RunForeground` 경로는 TUI와 동일 코드라 구조적으로 검증됨)
- [x] `docs/design.md` 갱신 (CLI 구조, 무인자=TUI 예외 사유, 상태 비공유 제약)
- [x] `README.md` 갱신 (CLI 사용법 절 추가)
- [x] `CHANGELOG.md` / `changelog/20260907.md`
