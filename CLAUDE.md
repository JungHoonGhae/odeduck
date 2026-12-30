# CLAUDE.md — odeduck

data.go.kr(공공데이터포털)의 OpenAPI **활용신청·인증키 발급·호출을 AI 에이전트가 대신**하게 하는
Go CLI + MCP. 사람은 정부 SSO 로그인 한 번만 하고 이후 포털 작업을 에이전트가 잇는 것이 핵심.

## 현재 상태 (2026-09-16)

- MCP 목표 실행은 연결된 host가 판단하며 별도 agent CLI는 필요하지 않다. 상세 지침은 `read_guide`로
  필요한 topic만 읽고, 상태는 기본적으로 변경분을 반환한다(`fullState:true`로 snapshot 복구).
  `modelUsage`는 추가 모델 호출만 기록하며 host 사용량은 포함하지 않는다. 별도 검토는 선택 사항이고
  `review_required`와 독립 검토된 `output_ready`를 구분한다.
- 현재 개발은 `INTENT.md`의 요청에 따라 재개했다. CLI/MCP의 기본 목표 실행 이름은 `goal`이다.
  `--review-with`는 고정된 수신자에게 선택 근거를 보내 보고·분석·요청 범위를 검토하도록 명시한다.
  실제 실행 전 카탈로그·의미 검색을 점검하고, 검색 환경 복구 후 같은 목표의 `retry_search`를 지원한다.
  전체 INTENT 완료나 프로세스 재개를 뜻하지 않는다. 기존 `solve`는 CLI 호환 명령이다.
- v0.19.0은 실험적 `solve`·MCP `advance_goal`을 공통 목표 실행기로 제공한다. API·CSV·ZIP·XLSX·STD
  관측, 과거 FILE 버전·등록된 보조 문서·월간 export, 선택 근거·선집계·미대응 결과·비교 근거를 지원한다.
  명시한 수신자와 공개 권한 아래 별도 모델이 제한된 원천 보고·관계·계산·원천 인용 설명을 검토한다.
  등록된 작업의 마감이며 모델 판단은 현장·사람 검증을 보장하지 않는다. 범용 INTENT, 프로세스 재개와
  장기 장부 재사용은 미완료다. 요구사항별 상태는 `docs/specs/goal-driven-completion-plan.md`를 따른다.
- v0.18.0은 교차 데이터 연결 판정을 append-only 연결 근거 장부에 기록하고, MCP 세션의 최근 `call_api`
  profile 영수증과 요청·operation·delivery를 대조해 `sample_verified`를 제한한다. credential material,
  조작된 집계, 잘못된 data.go.kr 출처 URL은 거부하며 손상된 JSONL tail은 삭제하지 않고 오류로 알린다.
- v0.17.1은 한국어 공개 브랜드와 캐릭터 이름을 `오데덕`으로 정하고, 서로 무관해 보이는 분야에서
  질문의 나머지 짝을 찾는 인물로 README와 홍보 문구를 통일했다. CLI·MCP·저장소·Go module의 기술
  이름도 `odeduck`으로 통일했다.
- v0.16.2는 고신뢰 조사에서 의미 검색이 실제 사용되지 않으면 실패하는 CLI `--require-semantic`과 MCP
  `requireSemantic` 계약을 추가하고, FILE 관찰 범위를 bounded XLSX worksheet·다단 헤더까지 넓혔다.
  README에는 로그인 없는 첫 검색과 실제 연결 후보의 검증 경계를 기록했다.
- v0.16은 README의 공개 정체성을 문틈에서 조용히 얼굴을 내민 캐릭터와 한 줄 질문 중심으로 바꿨다.
  이름·문구·로고 경로의 기준은 `docs/brand/brand.json`이며, `go run ./scripts/sync-brand.go`가 README
  상단 블록을 갱신하고 CI의 `--check`가 불일치를 막는다.
- v0.14는 공식 월간 목록 CSV와 포털 제공형을 합친 약 9.6만 건의 prebuilt composite 카탈로그를
  릴리즈에 포함한다. API+FILE 복수 제공형을 보존하고, REST·LINK·FILE을 공통 `inspect_dataset`으로
  검사한 뒤 호출 가능한 계약만 신청·호출 흐름으로 넘긴다. 신규 통합 API+FILE 페이지, 공식 ODCloud
  Swagger, `multiCloudApiRequestForm` 신청 폼과 `api.odcloud.kr` HTTPS 호출을 지원한다.
- v0.12의 SafetyKorea, VWorld, FoodSafetyKorea, 서울 열린데이터광장 adapter와 11개 live canary를
  유지한다. SafetyKorea·FoodSafetyKorea·typed VWorld family는 provider-scoped key로 자동 호출하고,
  서울은 HTTPS 부재로 차단한다. v0.10의 connection discovery와 응답 필드 프로파일링을 유지한다.
- 목표 기반 카탈로그 검색, 선택형 Ollama 의미 검색, 검색→검사→활용신청→호출 MCP 흐름을 제공한다.
  discovery는 Generate→Search→Expand→Search→Compose→Search의 세 단계 검색으로 동작하며,
  Codex·Claude·Gemini는 전체 계획을, Cursor는 안전한 초기 검색 계획을 지원한다.
- data.go.kr KRDS 개편 파서와 세션 쿠키 회전 갱신을 적용했다.
- 온비드·나라장터·도매시장·중소기업 지원사업 API를 실계정으로 신청·승인·호출했다.
- 현재 설계 근거는 `docs/adr/`, discovery 계약은 `docs/specs/cross-domain-connection-discovery-v1.md`, 실제 검색 평가는
  `docs/research/connection-discovery-evaluation.md`와 `docs/research/semantic-search-evaluation.md`, 경쟁 조사는
  `docs/research/competitive-workflow-audit.md`와
  `docs/research/competitor-and-demand-cross-validation-2026.md`, 포털 경계는
  `docs/reverse-engineering/portal-catalog.md`가 단일 소스다. `docs/superpowers/specs/`와
  `docs/superpowers/plans/`는 최초 구현의 역사적 기록이고, 홍보 영상 제작 기록은
  `docs/promo/odeduck-agent-explainer.md`에 있다.

## 확정된 핵심 결정 (스펙 요약)

- **범위**: data.go.kr 전용, 깊게. 멀티포털(KOSIS·나라장터) 안 함.
- **호출 설계**: data.go.kr REST는 surface-only + 에이전트 주도, LINK는 검증된 provider adapter만
  typed 호출. 포털 명세를 임의로 추론하지 않으며, 외부 provider는 공식 계약·exact credential scope·
  typed operation registry가 있을 때만 호출한다. (kvote 국정수행 PDF 교훈.)
- **인터페이스**: CLI(사람) + MCP(에이전트), 같은 백엔드. kvote 패턴.
- **MCP tools**: 발견·분석·보고서처럼 산출물을 요구하는 요청은 `goal`로 시작한다. 개별 자료 접근은 catalog_search → inspect_dataset → apply(필요시) → call_api →
  record_connection_assessment. `describe_api`는 API-only 호환 surface이고 search_datasets,
  list_applications, list_connection_assessments는 보조 도구다. 인증키는 call_api 내부에서만
  사용하며 모델 컨텍스트로 반환하지 않는다.
  `call_api`는 key 생략 시 세션에서 자동 조회 → **검색→신청→승인확인→키→호출이 사람 개입 0**
  (로그인 1회 제외). 인증키는 `/iim/api/selectApiKeyList.do`의 `#pblisrCrtfcKeyPlain`에서 파싱.
- **인증키**: data.go.kr은 **계정당 일반 인증키 하나**(첫 신청 시 발급). 엔드포인트별 매칭 불필요.
  Encoding/Decoding 키 함정 있음 — 잘못 쓰면 조용히 실패, 에러 힌트로 surface.
- **로그인**: 정부 SSO는 자동화 안 함. 사람이 브라우저 1회(`odeduck login`) → **쿠키 추출 후 브라우저 종료**.
  읽기는 순수 HTTP(`internal/portal/session.go`), `apply`만 headless Chrome에 쿠키 주입해 폼 구동.
  tossinvest-cli의 storage-state 패턴을 이식(단, Python helper 없이 chromedp in-process).

## kvote에서 이식한 기반 (검증된 코드)

`~/workspace/projects/oss-k-vote-cli` 의 다음을 복사 이식(공유 라이브러리 추출 안 함 — §5):
- `internal/datagokr/*` (browser·apply·accounts·daemon·config) — 활용신청 CDP-attach 자동화의
  원형. 손 검증된 로직(SSO 트램펄린·JS 다이얼로그·
  `currentMyMenuId` 쿠키 전제) 그대로 가져올 것.
- `internal/nec` 의 datasets·openportal 검색 부분 → `internal/portal/search.go`.
- `internal/output`, `internal/version`, CLI/MCP 패턴, goreleaser·install.sh/ps1 파이프라인.
- NEC 전용 하드코딩 API(turnout/winners/elections)는 **가져오지 않음** — 범용 call_api로 대체.

## 신규로 구현한 것 (스펙 §4)

- `internal/apicall/describe.go` — OpenAPI 상세페이지 → REST 명세 또는 LINK 외부 제공기관 handoff surface.
- `internal/apicall/external_adapter_<기관>.go` — 바깥 기관 하나의 주소 확인·요청·답 풀이·인증키 범위·점검 주소. 등록은 `external_adapter.go`의 `externalProviders` 한 곳.
- `internal/apicall/dataset_caller.go` — CLI/MCP 공통 REST/LINK dispatch와 typed operation gate.
- `internal/apicall/external_call.go`, `internal/providerauth/` — 모든 기관에 공통인 HTTPS·scope·크기·인증키 보호 규칙과 scope 제한 key lifecycle.
- `internal/apicall/call.go` — data.go.kr 계정 인증키 주입 + HTTP GET + XML→JSON + 에러코드 surface.
- `internal/agentplan/` — provider별 계획 생성과 검색 결과 기반 확장·조합, 안전한 abstention.
- `internal/discovery/` — 독립 CLI의 다단계 계획·검색·후보 선택 순서를 공통 검색 정책에 연결한다.
- `internal/goalwork/` — CLI/MCP 공통 목표·관측·실행·재계획·선택 근거와 별도 결과 검토를 관리한다.
- `internal/catalog/` — 공식 API·월간 CSV·웹 composite 수집, prebuilt snapshot, 키워드·의미 검색,
  release golden query gate, connection discovery의 제한·중복 제거·증거 경계.
- `internal/dataset/` — REST/LINK/FILE 공통 검사와 실제 FILE 자산·bounded CSV/DBF/XLSX schema 관찰.
- `internal/apicall/profile.go` — 호출 응답의 선택 필드에 대한 경로·고유값 프로파일링.
- `internal/connectionledger/` — 검증·차단·기각된 연결의 provenance, 시간, 집계 근거를 raw 값 없이 보존하고
  append-only JSONL 잠금·tail 복구·멱등성을 관리한다. `internal/mcpserver/evidence_receipts.go`가
  세션에 묶인 API profile 영수증을 발급해 sample 검증 gate를 적용한다.

## 경쟁 지형

검색→상세→호출 MCP와 9.6만 건 한국 카탈로그 검색기는 이미 존재한다. odeduck의 검증된 차이는
목표 기반 전체 카탈로그 탐색, API/FILE/LINK 실제 계약 검사, data.go.kr 활용신청·승인·키 재사용·
실호출을 하나로 연결하는 조합이다. 경쟁·수요 주장은
`docs/research/competitive-workflow-audit.md`와
`docs/research/competitor-and-demand-cross-validation-2026.md`의 고정 근거로만 갱신한다.

## 주의

- `.github/workflows/` 커밋은 git 토큰 **workflow 스코프** 필요(kvote에서 겪음, 해결됨).
- 이건 fragile scraping — data.go.kr HTML 바뀌면 파서가 조용히 빈 결과. `odeduck doctor`가
  각 seam(search·REST describe·LINK handoff·applications)을 라이브 호출해 drift를 시끄럽게 감지(CI용 exit 1).
  `doctor --adapters-only`는 4개 provider의 11개 canary와 180일 freshness만 점검한다. 주간 workflow는
  `doctor --skip-apply`로 로그인 없이 되는 포털 점검까지 실행하고(접속 실패는 `unreachable`로 구분)
  실패 시 canonical GitHub issue를 생성·갱신한다. LINK matcher, invocation, provider key 또는 revision을
  바꿀 때는 `docs/provider-adapters.md`의 contract-test 규약을 먼저 읽는다.
- **보안(HIGH, 해결됨)**: `daemon.go`에서 `--remote-allow-origins=*` 제거(스파이크
  `proto/cdp-origin`로 검증 — chromedp는 flag 없이 재부착, 외부 Origin은 Chrome이 403 거부).
  이전 kvote verbatim 이식이 세션탈취 표면을 열어뒀던 것을 닫음.
- 배포: goreleaser가 바이너리·카탈로그·checksum·install.sh/ps1을 같은 릴리스에 묶는다. 설치기는 공개
  GitHub HTTPS 다운로드와 인증된 private preview를 모두 지원하며, 공개 Homebrew 배포는 중단했다.
  코드 릴리스는 검증된 카탈로그를 재사용하고 전체 수집은 수동 `Catalog refresh` 작업으로 분리한다.
  원천 선택·검증 실패 시 조치는 `docs/adr/0001-html-scraping-over-api-discovery.md`의 배포 절차를 따른다.

## Testing

- 기본 검증: `go test ./...`
- 릴리즈 전: `go mod tidy -diff && go vet ./... && go test ./... && go build ./...`
- 기능·버그 수정은 같은 package의 `*_test.go`에서 public seam을 먼저 실패시키고 구현한다.
- 외부 provider 성공 응답은 fixture transport로, 계약 drift는 `odeduck doctor --adapters-only`로 나눠 검증한다.
- 인증·로그아웃 테스트는 실제 명령을 수동 실행하지 않는다. macOS의 `os.UserConfigDir`는 `XDG_CONFIG_HOME`만으로
  격리되지 않으므로 테스트에서는 `HOME`, `XDG_CONFIG_HOME`, `APPDATA`를 모두 임시 경로로 지정한다.

## Agent skills

### Product intent

목표 기반 탐색·연결 아키텍처의 사용자 의도는 @INTENT.md 에 있다. 해당 기능을 변경하거나 완료를
판정할 때 `docs/specs/goal-driven-completion-plan.md`의 요구사항별 검증 근거까지 확인한다.

### 작업별 개발 Skills

| 작업 | 진입점 |
| --- | --- |
| 사업 후보·구매자·대체재·수익화 가설 검증 | `.agents/skills/odeduck-business-harness/SKILL.md` |
| 목표 실행·검색·데이터 연결 설계, 결과 정확도·완주 검증 | `.agents/skills/odeduck-graph-engineering/SKILL.md` |

각 진입점에서 현재 작업에 필요한 reference만 읽는다. 일반 사용은 `skills/odeduck/`으로 안내한다.
스킬을 확장할 때는 [개발용 Skill 확장 기준](docs/agent-skills.md#개발용-skills를-확장할-때)에 따라
저장소 원칙·개발 판단·제품 실행 계약의 소유 위치를 유지한다.

### Issue tracker

canonical tracker는 `JungHoonGhae/odeduck`의 GitHub Issues다. 구현 spec과 장기 문서는 저장소에
versioned Markdown으로 두고, 추적 이슈에서 링크한다. See `docs/agents/issue-tracker.md`.

### Triage labels

기본 5개 canonical 라벨(needs-triage/needs-info/ready-for-agent/ready-for-human/wontfix). See `docs/agents/triage-labels.md`.

### Domain docs

single-context — 루트 `CONTEXT.md` + `docs/adr/`. See `docs/agents/domain.md`.
