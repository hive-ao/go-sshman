# 에이전트 모드(`--agent`)와 허용 목록

## 배경

사람 요청(2026-11-05): "go-sshman 도 mcp 가 필요하다", "go-sshman, go-sysman, go-diskman 은 해당 저장소에서 관리된다. 이유는 콘솔에서 직접 사용하기도 하는 도구이다." — 저장소는 그대로 두고, MCP(`hive-ao/go-mcp-server` `services/sshman-mcp`)가 부를 비대화형 계약만 더한다. 이미 있는 직접 명령(`tunnel`·`host`·`config`, [20260907-cli-direct-commands.md](20260907-cli-direct-commands.md))에 `--agent`를 얹는다.

사람 결정(2026-11-04): 되돌릴 수 없는 명령은 이미 만든 것까지 기본으로 막고 설정으로 허가하면 연다.

## 결정 (이 작업자 판단, 사람이 뒤집으면 바꾼다)

| 명령 | `--agent`에서 | 이유 |
|---|---|---|
| `tunnel list`·`host list`·`tunnel stop`·`tunnel open`·`tunnel start`(-N) | 열림 | 조회·되돌릴 수 있는 제어. 비밀번호 값은 어디에도 안 나온다 |
| TUI·`host connect`·대화형 터널의 `tunnel start`·`--ask-password` | 늘 거부(`refused`) | 터미널이 필요한 대화형 세션 |
| `tunnel add`·`edit`·`rm`, `host add`·`edit`·`rm`, `config export-ssh` | 허용 목록에 있을 때만(`not_allowed`) | 터널 항목은 `Command`·`Args`를 담고 `tunnel start`가 그대로 실행한다 → 에이전트가 항목을 쓰면 임의 명령 실행. `rm`은 키체인 비밀번호도 지운다. `export-ssh`는 `~/.ssh/config`를 덮어쓴다 |

- 허용 목록: `~/.config/hive-cli/allow.yaml`의 `sshman:` 아래 명령 경로(예: `tunnel rm`). 환경변수·플래그로 열거나 위치를 바꿀 수 없다.
- 봉투는 로컬 구현(비공개 go-platform-cli에 의존하지 않는다).

## 진행

- [x] `internal/allow`(+테스트), `internal/cli/agentmode`(봉투·가로채기·정책), 루트 `--agent`·`--json`, `tunnel start` 대화형 거부
- [x] `internal/cli/agent_test.go`: 닫힌 명령 8종 기본 거부, 허용 후 add→list, 다른 명령은 계속 닫힘, 터미널 명령 거부, 대화형 터널 start 거부, 오류 코드, 빈 목록
