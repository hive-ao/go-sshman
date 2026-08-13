# TUI 사용성 개선 — 2026-08-13

## 목표

TUI 코드 리뷰에서 찾은 6가지 개선사항을 적용한다: 터널 에러 사유 노출, 전체중지(`ctrl+k`) 확인, 폼 입력창 반응형 너비, 전체 키맵 도움말(`?`), 필터링 매칭 개수 표시, `startingBadge` 죽은 코드 정리.

---

## 범위(대상)

| 추가/변경할 함수 | 시그니처 | 용도 |
|---|---|---|
| `newTunnelForm` (변경) | `(t *config.TunnelEntry, editIdx int, envs []string, width int) TunnelForm` | 터미널 폭에 맞춰 필드 너비 조정 |
| `newHostForm` (변경) | `(h *config.HostEntry, editIdx int, envs []string, width int) HostForm` | 위와 동일 |
| `keys.Help` (추가) | `key.Binding` | `?` 키로 전체 키맵 도움말 토글 |
| `Model.helpView` (추가) | `() string` | 키맵 도움말 오버레이 렌더링 |
| `FormModeConfirmStopAll` (추가) | `FormMode` 상수 | ctrl+k 확인 다이얼로그 상태 |

내부(unexported) 함수 위주라 외부 API 영향은 없다.

---

## 작업 항목

### 1. 터널 에러 사유 노출
- [x] `tunnelItem.Description()`(`internal/ui/model.go:110`)에 `StatusError`일 때 `t.process.ErrMsg()`를 `errorBadge` 스타일로 추가
- [x] 긴 에러 메시지는 리스트 한 줄 폭에 맞춰 truncate (40자)

### 2. `ctrl+k`(전체중지) 확인 다이얼로그
- [x] `FormModeConfirmStopAll` 상수 추가 (`internal/ui/form.go`)
- [x] `Update()`의 `keys.StopAll` 분기 수정: 실행 중인 터널이 1개 이상이면 확인 다이얼로그를 열고, 0개면 기존처럼 즉시 처리
- [x] `updateOverlay()`에 `FormModeConfirmStopAll` 케이스 추가 — confirmed 시 `StopAll()` 실행
- [x] 다이얼로그 메시지: "전체 터널 중지 (N개 실행 중)" — `ConfirmDialog`에 `title` 필드를 추가해 삭제 확인과 문구를 구분

### 3. 폼 입력창 반응형 너비
- [x] `newTunnelForm`/`newHostForm`에 `width int` 파라미터 추가, `clampFieldWidth()`로 필드 너비 clamp
- [x] 호출부 6곳(Add/Edit/Clone × Tunnel/Host) 모두 `m.width` 전달

### 4. 전체 키맵 도움말(`?`)
- [x] `keys.Help` 바인딩 추가 (`?`)
- [x] `Model`에 `showHelp bool` 필드 추가
- [x] `helpView()` 추가: 기존 `formBoxStyle`을 재사용해 전체 키 목록 렌더링
- [x] `View()`/`Update()`에 `showHelp` 분기 연결, `esc` 또는 `?`로 닫기

### 5. 필터링 중 매칭 개수 표시
- [x] `View()`의 헤더 문자열에서 `FilterState()`가 `Filtering`/`FilterApplied`일 때 "필터: N/전체" 표시 (`filterCountSuffix()`)

### 6. `startingBadge` 죽은 코드 정리
- [x] `startingBadge` 변수와 `_ = startingBadge` 라인 삭제

### 7. (구현 중 발견) tick 재예약 버그 수정 — 계획에 없던 추가 수정
- [x] 폼/도움말 오버레이가 열려 있으면 `tickMsg`가 `KeyMsg`가 아니라서 무시되고 `tickCmd()` 재예약도 끊겨, 오버레이를 한 번이라도 열면 이후 터널 상태(uptime 등)가 영구히 멈추는 기존 버그 발견. `Update()` 최상단에서 오버레이 상태와 무관하게 `tickMsg`를 항상 먼저 처리하도록 재구성.

### 8. (실행 테스트 중 발견) 필터 사용 후 `esc`로 앱이 조용히 종료되는 버그 수정 — 계획에 없던 추가 수정
- [x] `tmux`로 실제 구동 검증 중 재현: `/` 필터를 한 번 쓰고 취소한 뒤 `esc`를 누르면 `mgr.StopAll()`을 거치지 않고 앱이 즉시 종료됨.
- [x] 원인: `newStyledList()`(`internal/ui/model.go`)가 `l.KeyMap.Quit.SetEnabled(false)`로 리스트 내장 quit 키(`q`/`esc`)를 생성 시점에만 껐는데, bubbles/list는 필터 상태가 바뀔 때마다 `Quit.SetEnabled(!disableQuitKeybindings)`로 재계산한다. 전용 API(`DisableQuitKeybindings()`)를 쓰지 않아 `disableQuitKeybindings` 플래그가 계속 false로 남았고, 필터를 한 번이라도 쓰면 quit이 다시 켜졌다.
- [x] 수정: `l.KeyMap.Quit.SetEnabled(false)` → `l.DisableQuitKeybindings()`로 교체. tmux로 동일 시나리오(필터→취소→esc 반복) 재검증, `q`로는 여전히 정상 종료됨을 확인.

### 9. (`보여줘 실행해서` 데모 중 발견) 필터링 중 매칭 개수가 주기적으로 0으로 깜빡이는 버그 수정 — 계획에 없던 추가 수정
- [x] 데모용 tmux 구동 중 재현: `/` 필터로 "vault" 입력 시 "필터: 2/12"가 나와야 하는데 종종(특히 몇 초 대기 후) "필터: 0/12"로 표시됨. 처음엔 `?` 도움말 키가 `m.showHelp = true` 뒤 `return`이 없어 같은 키가 리스트로 이중 전달되는 문제로 오인했으나(그 자체는 실재하는 별개의 결함이라 함께 고침, 아래 참고), `?`를 전혀 안 누른 순수 필터링만으로도 동일 증상이 재현되어 진짜 원인이 아님을 확인.
- [x] 진짜 원인: `refreshTunnelList()`가 매초 `tickMsg`에서 `list.SetItems()`를 호출하는데, bubbles/list의 `SetItems()`는 필터링 중(`Filtering`/`FilterApplied`)이면 `filteredItems`를 즉시 `nil`로 비우고 재계산용 `tea.Cmd`를 반환한다. 이 cmd를 스레딩하지 않고 버려서, 매초 필터 결과가 사라졌다가 다음 키 입력이 있을 때만 복구됨.
- [x] `refreshTunnelList()` 자체가 불필요하다는 것도 확인: `tunnelItem`/`hostItem`은 살아있는 `*tunnel.Process` 포인터를 들고 있어 `Title()`/`Description()`이 렌더링 시점에 상태를 직접 읽는다. 구조 변경(추가/수정/삭제)은 이미 `rebuildTunnelList()`/`rebuildHostList()`가 별도로 처리한다.
- [x] 수정: tick 핸들러에서 `refreshTunnelList()` 호출 자체를 제거. `?` 이중 전달 방지용 `return m, nil`도 함께 유지(별개 결함이지만 근본 원인은 아니었음). tmux로 3회 병렬 재검증(즉시/3초 후 모두 "필터: 2/12" 일관되게 표시), `?`→esc→필터 원래 재현 시나리오도 재검증 완료.

---

## 결정 사항

- 도움말 오버레이는 `FormMode` enum이 아니라 별도 `showHelp bool`로 관리한다 — 폼 미편집 상태에서 두 탭 어디서나 호출 가능해야 하는데, FormMode는 편집 오버레이 전용 상태 머신이라 결합하면 탭별 예외 처리가 늘어난다.
- ctrl+k 확인은 실행 중 터널이 0개면 다이얼로그 없이 무시한다 — 중지할 대상이 없는데 확인을 묻는 건 불필요한 마찰이다.
- 폼 너비는 오버레이를 여는 시점의 `m.width` 1회만 반영한다 — 폼이 열린 채로 터미널을 리사이즈하는 경우는 드물고, 지원하려면 모든 오버레이에 `WindowSizeMsg` 재계산 로직을 추가해야 해 비용 대비 효과가 낮다.
- 에러 메시지 truncate 길이는 기존 command truncate(72자 기준)와 별도로 더 짧게(40자) 잡는다 — description 한 줄에 uptime/remap/hint까지 같이 표시되므로 에러 메시지가 너무 길면 다른 정보를 밀어낸다.

---

## 진행 상태

구현 완료. `go build`/`go vet`/`go test`/`gofmt` 모두 통과. 인터랙티브 TUI 특성상 실제 키 입력(`?`, `ctrl+k` 등) 수동 확인은 사용자 몫으로 남김.
