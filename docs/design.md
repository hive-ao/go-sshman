# sshman 설계 문서

## 개요

단일 프로세스 TUI 앱. 데몬이나 별도 서버 없이, SSH ControlMaster 소켓을 이용해 포트 포워딩 터널을 백그라운드에 유지한다.

- **프레임워크**: bubbletea (Elm 스타일 MVU 아키텍처)
- **플랫폼**: macOS, Windows
- **Go 버전**: 1.25+

---

## 컴포넌트 구조

```
cmd/
  main.go              진입점 — os.Exit(cli.Execute())만 호출

internal/
  cli/
    root.go            NewRootCmd()·Execute() — 루트 커맨드, 도메인 서브커맨드 연결
    tui.go             runTUI(ctx) — bubbletea 실행부 (구 main.go), "tui" 서브커맨드
    clictx/            Context{Store, Mgr} — PersistentPreRunE에서 1회 로드
    cliutil/           RunForeground(전경 실행+비밀번호 자동입력), PromptPassword(echo 없는 입력)
    tunnelcmd/         sshman tunnel {list,start,stop,add,edit,rm,open}
    hostcmd/           sshman host {list,connect,add,edit,rm}
    configcmd/         sshman config export-ssh
  config/
    store.go           TunnelEntry·HostEntry·Store 정의, JSON 저장소, SSH config 쓰기, CRUD
    parser.go          ParseSSHConfig — SSH config 파일 파서 (공개 API, 현재 미사용)
    store_test.go      config 패키지 단위 테스트
  tunnel/
    tunnel.go          Process·Manager — ControlMaster 기반 터널 수명 주기
  keychain/
    keychain.go        OS 키체인(macOS Keychain / Linux Secret Service) read/write 래퍼 + SaveWithMigration(rename 시 키 이전)
  sshpass/
    sshpass.go         sshpass 설치 확인 + 커맨드 래핑 (SSHPASS env var)
  sshrun/
    sshrun.go          ApplyPassword·WithDefaultSSHOption — ui/cli 공용 SSH 실행 준비 로직
  browser/
    browser.go         Open(url) — OS별 브라우저 실행, ui/cli 공용
  output/
    output.go          Format(human|json)·Tabler·Write — CLI list류 출력 포맷터
  ui/
    model.go           bubbletea Model — Update/View 루프, 키 바인딩, 렌더링
    form.go            TunnelForm·HostForm·ConfirmDialog 오버레이
```

### CLI ↔ TUI 관계

`sshman`은 TUI와 CLI 직접 명령을 모두 제공한다. **인자 없이 `sshman`만 실행하면 TUI가 뜬다** (`sshman tui`와 동일) — `~/.claude/guidelines/go-cli.md`의 "루트 커맨드는 인자 없으면 도움말만 출력한다" 원칙에 대한 **명시적 예외**다. 기존 사용 습관(`sshman` 한 마디로 TUI 진입)을 깨지 않는 것이 CLI 서브커맨드 추가보다 우선한다는 사용자 판단(2026-09-07)에 따른 것이다. `sshman tunnel ...`/`sshman host ...`/`sshman config ...`는 각각 TUI의 동일 기능을 셸에서 직접 호출할 수 있게 한다 (`docs/tasks/20260907-cli-direct-commands.md` 참고).

**공유 로직 분리 원칙**: 비밀번호 자동 입력(`sshrun`), 브라우저 열기(`browser`), 비밀번호 키 이전(`keychain.SaveWithMigration`)은 TUI 전용 로직이 아니라 CLI도 동일하게 필요하므로 `internal/ui` 밖으로 분리했다. `ui`와 `cli`는 이 패키지들을 호출만 하고 서로를 참조하지 않는다(`go.md`의 "상위→하위" 의존 원칙).

### 에이전트 모드 (`--agent`) — 2026-11-05

`sshman-mcp`(go-mcp-server)와 스크립트가 부르는 비대화형 계약. 이 저장소는 콘솔에서 직접 쓰는 도구라 그대로 두고(사람 결정), 필요한 만큼만 더했다.

- **봉투**: hive CLI 공통 `{status,data,meta}`/`{status:"error",error:{code,message,human_command}}`. 명령 코드는 바꾸지 않고 `internal/cli/agentmode.Run`이 stdout을 가로채 감싼다 — JSON으로 나온 것(`--output json`의 list)은 그대로 `data`, 나머지는 `{"message": …}`. stdin은 `/dev/null`이라 프롬프트가 멈추지 않고 바로 실패한다. 비공개 `go-platform-cli`에 의존하지 않고 로컬로 구현한다.
- **정책**(`agentmode.Policy`, 루트 `PersistentPreRunE`에서 명령 경로별로 한 곳):
  - 늘 거부(`refused`, 종료 4): TUI·`host connect`·대화형 터널의 `tunnel start`·`--ask-password`. 터미널이 필요하고, 에이전트가 임의 ssh 세션을 여는 길이다.
  - 기본으로 막힘(`not_allowed`, 종료 4): `tunnel add|edit|rm`·`host add|edit|rm`·`config export-ssh`. **터널 항목은 `Command`와 `Args`를 담고 `tunnel start`가 그대로 실행한다** — `tunnel add t --command sh -- -c '…'` 후 `tunnel start t`가 임의 명령 실행이라, 항목을 쓰는 명령은 되돌릴 수 있어도 닫는다. `rm`은 키체인 비밀번호도 지운다. 여는 것은 사람이 공용 허용 목록(`~/.config/hive-cli/allow.yaml`의 `sshman:`)에 넣는 것뿐이다(사람 결정 2026-11-04, `internal/allow`). 환경변수·플래그로 열거나 파일 위치를 바꿀 수 없다(홈은 passwd의 uid 홈, 테스트만 `allow.SetPathForTest`).
  - 열림: `tunnel list`·`host list`·`tunnel start`(-N)·`tunnel stop`·`tunnel open`.
- **한계**: 허용 목록을 연 사람의 셸이 `allow.yaml`을 고치는 것은 막을 수 없다. `tunnel start`는 사람이 만든 항목의 명령을 실행하므로, 항목을 만드는 쪽(허용 목록으로 연 add·edit, 또는 사람)이 신뢰 경계다.

### CLI 실행 모델 — 상태 비공유

CLI 서브커맨드는 호출마다 새 프로세스로 뜬다. TUI처럼 `tunnel.Manager`에 실행 상태(`status`/`startedAt`/포트 재배정)가 메모리에 남지 않으므로, **모든 CLI 명령은 SSH ControlMaster 소켓 파일의 생존 여부(`tunnel.SocketAlive`)만으로 실행 상태를 판단한다.** `tunnel list`의 uptime은 항상 표시하지 않는다(과거 시작 시각을 알 방법이 없음). `tunnel open`은 포트 재배정 정보(`PatchPortConflicts`의 결과)를 알 수 없다 — 재배정은 그 터널을 **시작한 프로세스의 메모리에만** 남으므로, 시작 시 포트 충돌이 없었던 터널만 `tunnel open`으로 정확히 열린다.

`tunnel.CleanupAllSockets()`(잔여 소켓 정리)는 **TUI 실행 경로(`cli.runTUI`)에서만** 호출한다. CLI 서브커맨드 공통 초기화(`clictx.Context.Load`)에서 호출하면 `tunnel list` 한 번에 사용자가 띄워둔 다른 모든 터널이 강제 종료된다 — 세션 시작(TUI 진입) 시점에만 의미 있는 정리이기 때문이다.

---

## 데이터 흐름

```
main.go
  └─ config.LoadStore()
       ├─ 최초 실행: ~/.ssh/config 파싱 → Hosts 임포트, 기본 Tunnels 생성 → config.json 저장
       └─ 이후 실행: ~/.config/sshman/config.json 읽기
            └─ Environments 필드 없으면 기본값 ["dev","stage","prod"] 으로 초기화
  └─ ui.NewModel(store)
       ├─ tunnel.NewManager() 생성
       └─ store.Tunnels / store.Hosts → list.Item 변환
  └─ tea.NewProgram() → bubbletea 이벤트 루프 시작
       └─ Init() → tickCmd (1초 tick, 터널 상태 갱신용)
```

---

## 데이터 구조

### Store (`~/.config/sshman/config.json`)

```json
{
  "environments": ["dev", "stage", "prod"],
  "tunnels": [
    { "env": "dev", "name": "vault", "command": "ssh", "args": [...] }
  ],
  "hosts": [
    { "env": "dev", "name": "bastion", "hostname": "1.2.3.4", "user": "admin", "port": "22" }
  ]
}
```

- `environments`: 사용 가능한 환경 목록. 신규 env 사용 시 자동 추가 (`addEnvIfNew`).
- `env` 필드는 선택적(`omitempty`). 없으면 빈 문자열로 취급.

### 이름 중복 제한

`(env, name)` 쌍이 유일해야 한다. 같은 이름이라도 다른 env면 허용.

| env | name | 결과 |
|-----|------|------|
| dev | vault | ✓ |
| prod | vault | ✓ (다른 env) |
| dev | vault | ✗ (중복) |

---

## 터널 수명 주기

### 터널 유형 구분

`Args`에 `-N` 플래그 유무로 구분한다.

| 유형 | `-N` | 동작 |
|------|------|------|
| Interactive (bastion) | 없음 | `tea.ExecProcess`로 TUI 중단 → SSH 터미널 직접 연결 |
| Port-forward | 있음 | ControlMaster 전략 (아래 참고) |

### ControlMaster 전략 (포트 포워딩)

SSH 패스워드·키 passphrase 입력이 필요하므로 최초 연결은 포그라운드에서 진행하고, 인증 후 마스터 소켓을 백그라운드에 유지한다.

```
1. tea.ExecProcess 로 TUI 일시 중단
2. SSH 실행: -M -S <socket> -o ControlPersist=yes (포그라운드)
   → 터미널에서 패스워드 / passphrase 입력 가능
3. SSH 연결 후 -N 세션은 백그라운드에서 ControlPersist 로 유지
4. ExecProcess 반환 시:
   ├─ socketAlive() == true  → Process.MarkRunning()
   └─ socketAlive() == false → Process.MarkStopped(err)
```

소켓 경로: `~/.ssh/sshman-sockets/<터널이름>.sock`

상태 확인은 소켓 파일에 Unix domain socket dial(300ms timeout)로 판단한다. Windows에서는 `ModeSocket` 비트 검사를 생략한다.

### 포트 충돌 자동 해결

`tunnel.PatchPortConflicts(args)` — 시작 직전에 `-L localPort:...` 형태의 포트가 이미 사용 중이면 `net.Listen("tcp", "127.0.0.1:0")`으로 빈 포트를 찾아 대체한다. 원본 `config.TunnelEntry.Args`는 수정하지 않는다 (세션 한정).

재배정 정보는 `Process.remappedPorts`에 저장되어 터널이 실행 중인 동안 리스트 Description에 `⚠ 40022→54892` 형식으로 상시 표시된다. 중지 시 초기화. `openBrowser`도 재배정된 포트를 우선 사용한다.

**ConnectTimeout**: 포트 포워딩은 `BuildForegroundArgs()`에, interactive 접속(배스천·Hosts 탭)은 `execSSH`의 `withDefaultSSHOption`에서 `-o ConnectTimeout=15`를 기본 주입한다. args에 이미 `ConnectTimeout`이 있으면 개별 설정을 우선한다. 연결 불가 시 15초 후 에러로 복귀.

**Manager 키와 소켓 경로**: `entryKey(env, name)` 함수로 `env/name` 형식의 키를 생성한다 (env 없으면 `name`만). 소켓 경로도 같은 키 기반으로 생성(`dev_vault.sock`)하여, 이름이 같고 env가 다른 터널이 프로세스·소켓을 공유하는 문제를 방지한다.

**종료 시 전체 정리**: sshman 종료 시 항상 모든 터널을 중지한다.
- `q` 키 / `ctrl+c`: Update에서 `StopAll()` 호출 후 `tea.Quit` → bubbletea 정상 종료 → 터미널 복구
- `p.Run()` 반환 후 `main.go`에서 `mgr.StopAll()` 한 번 더 호출 (안전망)
- signal.Notify + os.Exit 패턴은 사용하지 않는다. os.Exit은 bubbletea의 터미널 복구를 건너뛰어 raw 모드로 터미널을 남기고, SSH 자식 프로세스를 orphan으로 만든다.

**시작 시 잔여 소켓 정리**: `tunnel.CleanupAllSockets()`가 `~/.ssh/sshman-sockets/` 디렉터리의 모든 소켓을 `ssh -O exit` 후 삭제한다. 비정상 종료로 소켓이 남아있어도 다음 실행에서 깨끗하게 시작한다.

---

## 설정 파일 관리

### SSH config (`~/.ssh/config`) 관리 전략

호스트 추가·수정·삭제 시 `Store.WriteSSHConfig()`가 자동 실행된다. `ctrl+e`로 명시적 내보내기도 가능하다. sshman 관리 영역만 마커로 구분하여 기존 내용을 보존한다.

**SSH Host alias 규칙**: `<env>-<name>` (env 없으면 `<name>` 그대로)

```
# --- sshman managed hosts begin ---

Host *
    ServerAliveInterval 60
    StrictHostKeyChecking no

Host dev-bastion          ← env:"dev", name:"bastion"
    HostName 192.0.2.10
    ...

Host prod-bastion         ← env:"prod", name:"bastion"
    HostName 192.0.2.30
    ...

# --- sshman managed hosts end ---
```

마커 밖의 내용은 그대로 유지된다. **터널은 SSH config에 기록하지 않는다.**

ProxyJump 필드는 SSH alias 형식으로 저장한다 (예: `"proxy_jump": "dev-bastion"`).

---

## 비밀번호 자동 입력 (sshpass + OS 키체인)

SSH 비대칭 키를 쓰지 않는 사용자를 위해, 접속·터널 최초 연결 시 비밀번호를 자동으로 채워준다. macOS/Linux만
지원한다 (`sshpass`가 Windows용 표준 도구가 아니라 `plink.exe` 등 별도 명령 체계가 필요하므로 이번 범위에서
제외 — 아래 "제약 및 설계 결정" 참고).

```
Hosts/Tunnels 탭 enter·space (ui) / tunnel start·host connect (cli)
  └─ execSSH() / startTunnel() (ui)  ·  cliutil.RunForeground() (cli)
       └─ sshrun.ApplyPassword(cmdName, args, pwKey)
            ├─ keychain.Get(pwKey) 없음        → 원래 명령 그대로 실행 (기존 동작)
            ├─ 있음 + sshpass.Available()      → sshpass.Wrap() 으로 감싸 SSHPASS env로 실행
            └─ 있음 + sshpass 미설치            → 원래 명령 그대로 실행 + 경고 메시지 추가
```

`sshrun.ApplyPassword`/`sshrun.WithDefaultSSHOption`은 `internal/sshrun`의 공개 함수로, TUI(`ui.execSSH`/`ui.startTunnel`)와 CLI(`cliutil.RunForeground`)가 동일하게 호출한다 — SSH 실행 준비 로직이 두 곳에서 어긋나지 않도록 한 곳에 둔다.

- **키체인 조회 키**: `keychain.Key(kind, env, name)` → `"host:dev:bastion"` 형식. Host/Tunnel의
  `(env, name)` 쌍이 이미 유일하므로(위 "이름 중복 제한") 별도 ID 없이 그대로 키로 쓴다.
  `config.json`에는 비밀번호는 물론 저장 여부 플래그도 넣지 않는다 — 스키마 변경 없음.
- **폼에 평문을 채우지 않는다**: 편집 폼(`HostForm`/`TunnelForm`)을 열 때 기존 비밀번호 값을 절대
  textinput에 넣지 않고, `keychain.Get`으로 존재 여부만 확인해 placeholder를 "(저장됨 — 변경하려면
  새로 입력)"로 바꾼다. 저장 시 필드가 비어 있으면 기존 값을 그대로 둔다.
- **리네임 시 키 이전**: `keychain.SaveWithMigration()`이 편집 저장 시 이전 `(env, name)`으로 저장된
  비밀번호가 있으면 새 키로 옮기고 이전 키를 지운다 — 비밀번호 필드를 비워둔 채 이름만 바꿔도
  유실되지 않는다. TUI 폼 저장과 CLI `tunnel edit`/`host edit --new-name`이 동일하게 호출한다.
- **삭제 시 정리**: Host/Tunnel 삭제 시 `keychain.Delete()`를 함께 호출한다. 명시적으로 비밀번호만 지우는
  UI는 없다 — 지우려면 항목을 삭제 후 재생성한다.
- **Clone은 비밀번호를 복사하지 않는다**: 동일 비밀번호가 여러 항목에 암묵적으로 퍼지는 것을 막기 위한
  의도적 선택.
- **경고 메시지는 콜백 결과에 합쳐서 반환한다**: 처음엔 `tea.Batch(setStatus(warning), execCmd)`로
  별도 메시지를 띄우려 했으나, `tea.ExecProcess`가 완료된 뒤 콜백이 반환하는 "접속 종료"/"터널 시작됨"
  메시지가 곧바로 뒤따라와 경고를 덮어써 버려 사용자가 볼 수 없었다(tmux로 실제 재현·확인). 그래서
  `execSSH`/`startTunnel` 모두 경고 문자열을 콜백이 반환하는 최종 상태 메시지에 이어붙이는 방식으로
  수정했다.

---

## UI 레이어

### 키 바인딩

| 키 | 동작 |
|----|------|
| `space` | 터널 시작/중지 |
| `enter` | bastion SSH 접속 / Hosts 탭 SSH 접속 (`ssh <env>-<name>` alias 사용) |
| `o` | 브라우저 열기 (실행 중인 포트 포워딩 터널) |
| `a` | 추가 |
| `e` | 수정 |
| `d` | 삭제 |
| `c` | 복제 (편집 폼 오픈, 이름에 `_copy` suffix) |
| `ctrl+e` | SSH config 명시적 내보내기 |
| `ctrl+k` | 전체 터널 중지 (실행 중인 터널이 있으면 확인 다이얼로그) |
| `?` | 전체 키맵 도움말 토글 |
| `tab` | Tunnels ↔ Hosts 탭 전환 |
| `/` | 필터링 (env + name 대상) |
| `q` / `ctrl+c` | 종료 |

### 상태 모델 (`ui.Model`)

| 필드 | 역할 |
|------|------|
| `store` | 영속 데이터 참조 (단일 포인터) |
| `tunnelMgr` | 런타임 프로세스 상태 (`map[name]*Process`) |
| `activeTab` | 현재 탭 (`TabTunnels` / `TabHosts`) |
| `tunnelList`, `hostList` | bubbles list.Model |
| `formMode` | 오버레이 상태 (`None` / Add / Edit / ConfirmDelete / ConfirmStopAll) |
| `showHelp` | 전체 키맵 도움말 오버레이 표시 여부 |
| `statusMsg`, `statusExpiry` | 하단 상태 메시지 (4초 자동 소멸) |

### 리스트 quit 키 비활성화

`newStyledList()`는 리스트 내장 quit 키(`q`/`esc`)를 반드시 `l.DisableQuitKeybindings()`로 꺼야 한다. `l.KeyMap.Quit.SetEnabled(false)`를 생성 시점에 직접 호출하는 방식은 안 된다 — bubbles/list는 필터 상태가 바뀔 때마다 내부적으로 `Quit.SetEnabled(!disableQuitKeybindings)`를 재계산하는데, 이 `disableQuitKeybindings`(private 필드)는 `DisableQuitKeybindings()`를 거쳐야만 true로 유지된다. `SetEnabled(false)`만 호출하면 필터를 한 번이라도 쓰고 취소하는 순간 quit이 다시 켜져서, 앱 키맵에 안 걸린 `esc`가 리스트로 그대로 전달돼 `mgr.StopAll()`을 거치지 않고 앱이 즉시 종료된다.

### 오버레이 우선순위

`formMode != FormModeNone`이면 키 입력을 폼/확인 오버레이가 독점한다. `formMode == FormModeNone`이고 `showHelp`가 true이면 도움말 오버레이가 독점한다. 도움말은 `FormMode` state machine에 넣지 않고 별도 bool로 관리한다 — 두 탭 어디서나(폼 미편집 상태라면) `?`로 열 수 있어야 하는데, `FormMode`는 편집 오버레이 전용 상태라 결합하면 탭별 예외 처리가 늘어난다.

일반 키 스위치의 `keys.Help` 케이스는 `m.showHelp = true` 뒤에 `return m, nil`로 반드시 끝내야 한다. 그렇지 않으면 같은 `?` 키가 그 아래 catch-all(`m.tunnelList.Update(msg)`)로도 전달되는데, bubbles/list는 `?`를 자체 `ShowFullHelp`/`CloseFullHelp` 키로 예약해 둬서 리스트 내부 도움말 상태가 불필요하게 같이 토글된다.

`ctrl+k`(전체중지)는 실행 중인 터널이 1개 이상이면 `FormModeConfirmStopAll`로 확인을 받는다. 0개면 다이얼로그 없이 "중지할 터널이 없습니다" 상태 메시지만 표시한다. 확인 다이얼로그는 삭제 확인과 동일한 `ConfirmDialog` 타입을 재사용하며, `title` 필드로 "삭제 확인"/"전체 중지 확인" 문구를 구분한다.

### 렌더링 주기

`tickCmd`가 1초마다 `tickMsg`를 발행한다. `Update()` 최상단에서 오버레이 상태와 무관하게 항상 최우선으로 `tickCmd()`를 재예약한다 — 오버레이 분기 안에서 `tickMsg`를 그냥 삼키면(다른 메시지처럼 `return m, nil`) 재예약이 끊겨 오버레이를 한 번이라도 연 이후 렌더링(uptime 표시 등)이 영구적으로 갱신되지 않는다.

**tick에서는 `list.SetItems()`(구 `refreshTunnelList()`)를 호출하지 않는다.** `tunnelItem`/`hostItem`은 `mgr.GetOrCreate()`로 얻은 살아있는 `*tunnel.Process` 포인터를 들고 있어 `Title()`/`Description()`이 렌더링 시점에 소켓 상태·uptime을 직접 읽는다 — 매초 리스트를 다시 채울 필요가 없다. 게다가 bubbles/list의 `SetItems()`는 필터링 중(`Filtering`/`FilterApplied`)이면 `filteredItems`를 즉시 비우고 재계산용 `tea.Cmd`를 반환하는데, 이 cmd를 스레딩하지 않고 버리면 필터 결과가 매초 사라진다. 실제로 이 버그 때문에 필터링 중 매칭 개수가 주기적으로 0으로 깜빡였다 — tick에서 `SetItems()` 호출 자체를 제거해 해결했다. `list.Items()`를 다시 채워야 하는 경우(터널/호스트 추가·수정·삭제)는 `rebuildTunnelList()`/`rebuildHostList()`를 CRUD 완료 시점에 명시적으로만 호출한다.

### 폼 필드 너비

`TunnelForm`/`HostForm`은 생성 시점의 터미널 폭(`m.width`)을 받아 `clampFieldWidth()`로 각 입력 필드 너비를 좁은 터미널에 맞게 축소한다. 폼이 열린 채로 터미널을 리사이즈해도 필드 너비는 재계산하지 않는다 — 열린 폼을 리사이즈하는 경우가 드물고, 지원하려면 모든 오버레이에 `WindowSizeMsg` 재계산 로직이 필요해 비용 대비 효과가 낮다고 판단했다.

### 터널 에러 사유 표시

`tunnelItem.Description()`은 `StatusError`일 때 `Process.ErrMsg()`를 40자로 truncate해 `✗` 배지 스타일로 붙인다. 상태 메시지(`statusMsg`)는 4초 후 사라지므로, 그 이후에도 실패 사유를 리스트에서 바로 확인할 수 있게 하기 위함이다.

### 필터 매칭 개수

`list.SetShowStatusBar(false)`로 bubbles list 기본 상태바를 껐기 때문에, 필터링 중(`FilterState() == Filtering` 또는 `FilterApplied`)에는 헤더에 "필터: n/전체"를 별도로 붙여 매칭 개수를 보여준다.

### 리스트 표시 형식

```
● [dev] vault       ← 실행 중 (녹색 ●, env 배지, 이름)
○ [prod] eureka     ← 중지 (회색 ○)
✗ [stage] bastion   ← 에러 (빨강 ✗)
```

필터링(`/`)은 `env + " " + name` 을 대상으로 한다.

---

## 제약 및 설계 결정

- **데몬 없음**: SSH ControlMaster에 의존하므로 sshman 종료 후에도 소켓이 남아 있으면 터널은 유지된다. 단, 상태 추적 불가 (재시작 시 Running으로 복원되지 않음).
- **config/parser.go의 `ParseSSHConfig`**: 공개 API로 노출되어 있으나 내부에서는 `store.go`의 `loadSSHConfigHosts`(비공개)를 사용한다. 외부 소비자용 공개 API이거나 미정리 코드.
- **Windows ControlMaster**: OpenSSH for Windows는 Unix domain socket을 지원하므로 동일 전략이 작동한다. `socketAlive()`에서 `ModeSocket` 검사만 예외 처리.
- **기본 터널 목록**: `DefaultTunnelEntries()`에 env 필드가 포함된 DEV/STG/PROD 항목이 하드코딩되어 있다. 최초 실행 시에만 사용되며 이후 config.json이 우선한다.
- **SSH alias와 ProxyJump 일관성**: alias가 `<env>-<name>` 형식이므로 ProxyJump도 동일 형식으로 저장해야 SSH config가 올바르게 생성된다. UI 폼의 placeholder에 `dev-bastion` 예시를 표시한다.
- **비밀번호 자동 입력은 Windows 미지원**: `sshpass`가 Windows용 표준 도구가 아니어서(`plink.exe` 등
  완전히 다른 명령 체계 필요) 이번 범위에서 제외했다. `internal/sshpass`/`internal/keychain`의 Go 코드
  자체는 OS 분기가 없어 Windows에서도 컴파일은 되지만(`go-keyring`이 wincred를 지원), `execSSH`/
  `startTunnel`이 호출하는 `sshpass` 바이너리가 없으므로 항상 미설치 경고로 폴백한다. Windows 지원은
  `plink -pw` 기반 별도 래퍼가 필요해 후속 작업으로 미뤘다.
- **Linux는 별도 코드 없이 지원된다**: sshpass 래핑 로직은 순수 `exec.Command` 조작이라 OS 분기가 없고,
  `go-keyring`도 Linux Secret Service(D-Bus, gnome-keyring/kwallet)를 지원한다. `build.sh`는 로컬 OS가
  darwin이 아니면 이미 로컬 개발용 바이너리를 빌드해 왔으므로(위 "배포 대상은 macOS뿐" 주석 참고),
  sshpass 자동 설치 단계만 macOS(brew)/Linux(apt/dnf/pacman) 분기를 추가하면 된다. Secret Service가 없는
  headless Linux(데스크톱 세션 없음)에서는 `keychain.Get`이 에러를 반환하는데, 이 경우도 "비밀번호 없음"과
  동일하게 조용히 폴백해 연결 자체는 막지 않는다.
- **SSHPASS 환경변수의 트레이드오프**: 비밀번호를 `-p` 플래그가 아니라 `SSHPASS` 환경변수로 전달해
  `ps` 출력 노출은 막았지만, 같은 사용자 권한의 다른 프로세스가 `/proc/<pid>/environ`(Linux) 등으로
  자식 프로세스의 환경변수를 읽을 수 있는 구조적 한계는 남는다. SSH 키 대신 비밀번호 자동 입력을
  명시적으로 선택한 사용자를 위한 기능이므로 감수하는 트레이드오프로 문서화한다.
