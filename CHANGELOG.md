# Changelog

All notable changes to odeduck are documented here. Format follows
[Keep a Changelog](https://keepachangelog.com/); versions follow
[SemVer](https://semver.org/). The release workflow uses the `## [X.Y.Z]`
section matching a `vX.Y.Z` tag as the GitHub release notes.

## [Unreleased]

### Changed

- `odeduck doctor`가 접속 실패를 형식 변경(`drift`)과 구분해 `unreachable`로 표시합니다. 접속 실패는 다시 시도한 뒤
  판정하며, 종료 코드는 전처럼 1입니다.

## [0.22.1] - 2026-12-30

기능이 여럿인 REST API에서 둘째 기능부터 요청변수가 경고 없이 비고, 그 때문에 호출까지 막히던 문제를 고쳤습니다.
v0.22.0 이하를 쓰고 있다면 올리는 것을 권합니다.

### Fixed

- **둘째 기능부터 요청변수가 비던 문제**: 포털이 선택한 기능의 소제목을 `h4`에서 `h3`로 바꾸면서 `describe`와
  `inspect_dataset`이 요청변수를 읽지 못했고, 이를 알리지도 않았습니다. 필수 변수를 확인할 수 없어 `call_api`와
  `odeduck call --pk`도 그 기능의 호출을 거부했습니다. 이제 두 형식을 모두 읽습니다. 기능이 하나뿐인 API와 각 API의
  첫 기능은 영향을 받지 않았습니다.
- **FILE 자료의 공식 표준 메타데이터**: 포털이 `license`를 문자열에서 객체로 바꾸면서 표준 메타데이터 전체를 버리고
  HTML 값으로 대체하고 있었습니다(이쪽은 경고가 나왔습니다). 두 형식을 모두 읽고, 옮겨진 업데이트 주기 항목도 읽습니다.
  파일 내려받기는 영향을 받지 않았습니다.
- 요청변수 표나 `license`를 읽지 못하면 이제 `warnings`로 알립니다.

### Validation and limits

- 2026-12-30에 로그인 없이 포털에서 확인했습니다. 기능이 여럿인 API 4개에서 모든 기능의 요청변수를 읽었고,
  FILE 자료는 점검용 2개와 표본 4개에서 표준 메타데이터를 읽었습니다.
- 인증키가 필요한 실제 호출은 이번에 확인하지 않았습니다.
- 함께 배포하는 목록은 v0.22.0과 같은 2026-12-30 수집본입니다. 의미 검색 색인을 다시 만들 필요가 없습니다.

## [0.22.0] - 2026-12-30

등록된 제공기관의 인증키를 목표나 연결 근거에 직접 적으면 실행·저장 전에 거부하고, 호출 결과에 자료의 출처와 가져온 시각을 넣습니다.
설치할 때 함께 받는 공공데이터 목록도 2026-12-30 자료로 갱신했습니다.

### Added

- `call_api` 결과에 자료의 공식 페이지 주소(`sourceUrl`)와 가져온 시각(`retrievedAt`)을 넣고, 목표 실행(`goal`)의 API
  관측에도 공식 페이지 주소를 남깁니다.

### Changed

- **동작 변경**: 등록된 제공기관의 인증키 이름(`keyId`, `AuthKey`, VWorld의 `key`)에 값을 붙여 넣으면
  `goal`은 목표 글과 결정의 어느 항목이든 실행 전에 거부하고, 연결 근거 장부는 저장하지 않습니다. 거부 문구는 값을
  되풀이하지 않습니다. 예를 들어 다음 입력은 이제 거부됩니다(값은 가짜입니다).

  ```sh
  odeduck goal "AuthKey: FAKE1234-TYPED-KEY 로 리콜 제품을 찾아줘"
  ```

  인증키는 터미널에서 저장하세요. 명령 뒤에 키를 적지 않고, 명령이 물을 때 입력합니다.

  ```sh
  odeduck provider-key set safetykorea      # 또는 foodsafetykorea, vworld
  odeduck provider-key status               # 저장 여부만 표시하고 값은 출력하지 않음
  ```

- 이름이 그냥 `key`인 값은 일반 URL과 겹치므로 VWorld 주소·호출이나 LINK 자료의 연결 근거에서만 거부합니다.
  `goal`의 요청변수 이름 `key`는 전처럼 항상 거부합니다.
- 함께 배포하는 목록을 2026-09-09 수집본에서 2026-12-30 수집본으로 바꿨습니다. 설치 직후 목록이 오래됐다는 경고가 나오지
  않습니다(수집 14일 뒤부터 다시 나옵니다).

  | | v0.21.3 | v0.22.0 |
  | --- | --- | --- |
  | 전체 | 97,048 | 103,919 |
  | FILE | 84,725 | 91,370 |
  | REST | 7,230 | 7,453 |
  | LINK | 4,787 | 4,790 |
  | 표준데이터 | 300 | 300 |
  | 유형 미상 | 6 | 6 |

  7,650건이 새로 들어왔고 779건이 빠졌습니다.
- **의미 검색 색인을 만들어 둔 사용자**는 새 목록을 설치한 뒤 `odeduck catalog semantic-build`를 다시 실행하세요. 색인은 목록과
  정확히 맞을 때만 쓰이며, 다시 만들 때는 새로 생기거나 바뀐 자료만 계산합니다.

### Fixed

- 제공기관 호출의 형식 오류 문구가 직접 넣은 인증키를 되풀이하지 않도록 등록된 이름의 값과 저장된 키를 가립니다.
- `catalog sync`가 포털의 CP949 월간 목록 CSV도 읽습니다. UTF-8로 올바르지 않을 때만 CP949로 읽고, 어느 쪽으로도 깨끗하게
  읽히지 않으면 실패합니다.

### Validation and limits

- 의미 검색을 끈 로컬 목록 검색을 같은 실행 파일로 비교했습니다. 찾는 자료를 정해 둔 검색 20개에서 순위가 내려가거나 사라진
  경우는 없었습니다. 1개는 4위에서 3위로 올랐습니다.
- 새 자료 때문에 다른 검색의 상위 결과는 달라질 수 있습니다. 검색어가 모두 맞는 자료가 새로 생기면 일부만 맞던 자료는
  그 검색어의 결과에서 빠집니다.
- 의미 검색 순위와 제공기관 인증키가 필요한 실제 호출은 이번에 확인하지 않았습니다.

### 이전 버전에서 인증키를 직접 적었다면

v0.21.3 이하에서 위 이름으로 키를 적었다면 기록에 남았을 수 있습니다. 새 버전은 이미 저장된 기록을 고치지 않습니다.

- **연결 근거 장부**: `connection-evidence.jsonl`에서 `keyId`, `AuthKey`, `key=`를 찾아, 값이 든 줄을 통째로 지우세요.
  지우는 동안 odeduck을 쓰는 AI 앱은 종료합니다. 위치는 macOS `~/Library/Application Support/odeduck/`,
  Linux `~/.config/odeduck/`(`XDG_CONFIG_HOME`을 정했다면 그 아래 `odeduck/`), Windows `%AppData%\odeduck\`입니다.
- **`goal` 출력**: `goal`은 결과를 파일로 저장하지 않지만 JSON 출력에 목표 글이 들어갑니다. 출력을 저장하거나 공유했다면
  그 파일을 확인하세요.
- 목표 글은 연결된 AI나 계획 모델에도 전달됩니다. 키를 적은 적이 있다면 발급기관에서 다시 발급받고
  `odeduck provider-key set <기관>`으로 새 키를 저장하는 편이 안전합니다.

## [0.21.3] - 2026-12-30

여러 검색을 동시에 실행할 때의 메모리 사용을 줄이고, 포털 실시간 검색에서 제목이 맞는 API가 뒤로 밀리던 순서를 고쳤습니다.

### Fixed

- 카탈로그와 의미 색인을 프로세스 안에서 한 벌만 읽어 검색·살펴보기·신청·호출이 함께 씁니다. 동시에 여러 번
  검색해도 메모리가 호출 수만큼 늘지 않습니다. 파일이 바뀌면 다음 호출에서 새로 읽습니다.
- Ollama에 연결할 수 없으면 의미 색인을 읽지 않습니다. 후보와 순위는 같고, 진단에 색인 모델 이름은 나오지 않습니다.
- 목표 하나를 실행하는 동안 검색, 살펴보기, 호출이 같은 카탈로그 판을 읽습니다.
- 포털 실시간 검색(`odeduck search`, MCP `search_datasets`)이 파일데이터 묶음을 항상 먼저 보여 줘 제목이 맞는 API가
  뒤로 밀리던 순서를 고쳤습니다. 묶음 사이에서는 제목에 검색어가 더 많이 든 자료가 앞서고, 묶음 안의 포털 순서와
  결과 건수는 그대로입니다. 로컬 카탈로그 검색(`catalog search`)의 순위는 바뀌지 않습니다.

### Security

- Go 1.26.12, `golang.org/x/net` 0.64.0, `gobwas/ws` 1.5.0으로 올려 `govulncheck`가 보고한 취약점 5건을 해소했습니다.
  소스에서 설치하려면 Go 1.26.12 이상이 필요합니다.

### Validation and limits

- 메모리는 Apple M4 Max(macOS 26.7.5)에서 카탈로그 97,048건과 의미 색인(445 MB)이 있는 상태로 쟀습니다.

  | 조건 | v0.21.2 | v0.21.3 |
  | --- | --- | --- |
  | CLI `catalog search` 1회 최대, Ollama 꺼짐 | 1.3~1.9 GB | 0.36 GB |
  | MCP `catalog_search` 4개 동시 최대, Ollama 꺼짐 | 5.2 GB | 0.41 GB |
  | MCP `catalog_search` 4개 동시 최대, Ollama 켜짐 | 6.0 GB | 1.4 GB |

- MCP 서버는 읽은 카탈로그를 계속 들고 있습니다. **Ollama를 켜 두면 의미 색인까지 남아 쉬는 메모리가 늘어납니다.**
  위 4개 동시 검색 뒤 약 5분을 쉰 v0.21.3은 Ollama가 꺼져 있으면 약 0.29 GB, 켜져 있으면 약 0.77 GB를 썼습니다.
  MCP 서버를 끝내면 반환됩니다.
- Ollama 켜짐은 임베딩 응답을 흉내 낸 로컬 서버로 쟀으며 Ollama 자체의 메모리는 포함하지 않습니다.
  수치는 카탈로그 크기, 색인 유무와 운영체제에 따라 달라집니다.
- 포털 검색 순서는 검색어 18개로 전후를 비교했습니다. 찾는 자료가 6위나 2위에서 1위로 오른 경우가 5개였고 내려간 경우는
  없었습니다. 제목에 검색어가 없는 자료의 순서는 이 수정으로 좋아지지 않습니다.

## [0.21.2] - 2026-09-20

### Fixed

- 활용신청 확인 후 폼·대상 데이터·상세기능·활용목적·분류·동의·제출 경로가 바뀌면 제출을 차단합니다.
  확인 상태는 브라우저 안에 보관하고, 재검증과 1회 제출을 같은 실행에서 처리합니다.
- 제출 후 고정 4초 대기를 제거하고 포털 완료·검증 오류 응답을 최대 15초 기다립니다.
  응답이 없으면 신청내역을 확인하고, 결과가 불확실하면 자동 재제출하지 않고 확인 필요 오류를 반환합니다.

### Validation and limits

- 로컬 Chrome의 기존 REST·ODCloud 폼, 확인 후 필드·DOM·URL 변경, 1회 제출, 취소와 응답 대기를 검증했습니다.
- 실제 정부 계정에 새 활용신청을 제출하는 검증은 수행하지 않았습니다. 포털의 장기 가용성이나 속도 개선율을 보장하지 않습니다.

## [0.21.1] - 2026-09-16

현재 연결된 AI로 목표를 실행하고, 반복해서 전달하던 지침과 상태를 줄였습니다.
`v0.21.0` 배포는 Windows CI의 줄바꿈 문제로 공개 전에 중단했습니다. 상세 topic은 LF·CRLF 모두 지원합니다.

### Changed

- MCP 기본 경로는 연결된 host가 계획·해석하며 다른 agent CLI 설치가 필요하지 않습니다.
  별도 모델 검토는 선택 사항입니다. 단독 CLI `goal`은 `--review-with` 없이 계획 모델을 사용할 수 있고,
  검토 미설정 상태에서 계산 결과를 얻으면 추가 계획 호출 없이 artifact와 미검증 항목을 반환합니다.
- 기본 계획 지침은 약 54 KB에서 5.9 KB로 줄이고 `read_guide`로 필요한 상세 topic을 읽습니다.
  원천·연산·권한의 상세 계약과 결정적 검증은 유지합니다.
- MCP `goal`은 최초 snapshot 뒤 상태 변경분을 반환합니다. RFC 6902 `changes`를 이전 state에
  적용하며 `baseRevision`을 확인합니다. 맥락 복구·기존 전체 상태 소비자는 `fullState:true`를 사용합니다.

### Added

- `modelUsage`: 실제 자식 모델 호출별 바이트·시간과 provider 보고 입력·출력·캐시 토큰을 기록합니다.
  현재 Codex·Claude 보고 형식을 지원하며 미보고는 별도로 표시합니다. MCP host 추론·임베딩은 포함하지 않습니다.

### Validation and limits

- 동일한 계산 fixture에서 전체 응답 대비 변경분 전달은 약 45% 작았습니다. 지침은 89% 작아졌습니다.
  토큰·과금액이 같은 비율로 줄었다는 의미는 아닙니다. [검증 기록](docs/research/goal-efficiency-validation-2026-09-16.md).
- 기본 경로의 `review_required`를 독립 검토된 `output_ready`로 변경하지 않습니다. CLI는 미검토
  결과가 있더라도 목표 미완료 종료 코드를 유지하므로 JSON의 artifact와 evaluation도 확인해야 합니다.
- 단독 CLI에는 계획 모델이 필요합니다. CLI의 행동별 모델 호출, 프로세스 재개, INTENT 전체 완주는 남아 있습니다.

## [0.20.0] - 2026-09-16

목표를 말하면 필요한 공공데이터를 발견하고 결과와 근거까지 만드는 흐름을 `goal`로 통일했습니다.

### Changed

- CLI는 `odeduck goal`, MCP tool은 `goal`을 사용합니다. 데이터셋을 지정하지 않은 발견·조사·보고서·분석
  요청은 목표 실행으로 시작하며, 검색은 필요한 자료를 찾는 단계입니다. CLI의 `solve`는 기존 스크립트용으로 남습니다.
- `--review-with codex|claude|gemini`로 고정된 계획·검토 수신자와 선택 근거 전송을 명시합니다.
  보고·분석·요청 범위 검토에 쓰이던 여러 옵션을 묶었으며, 기존 옵션은 호환용으로 유지합니다.
  CLI `goal`은 이 설정이 빠졌다면 모델 호출 전에 설정 방법을 안내합니다.
- 넓은 발견 목표는 서로 다른 구체적 가설을 세우고 실제 후보를 검사하며 수정하도록 공통 계획 지침을 개선했습니다.
  소재·데이터셋·결합 정답을 지침에 고정하지 않습니다.

### Fixed

- 이전 대화를 참조하는 목표는 시작 시 `context`(CLI `--context`)로 필요한 맥락을 계획과 별도 검토에
  함께 전달할 수 있습니다. 원천 근거·권한·승인과 분리하고 크기·인증정보 검사를 적용합니다.
- 목표 실행 전에 같은 카탈로그와 의미 검색 경로를 점검하여 준비되지 않은 환경에서 계획 호출을 낭비하지 않습니다.
- 의미 검색 환경을 복구한 뒤 MCP의 같은 목표에서 `retry_search`로 진행할 수 있습니다. 원래 검색어·역할·
  목표 계약·실패 이력·만료·예산을 보존하며, 일반 검색으로 조용히 낮추지 않습니다.
- 실행 중인 바이너리·빌드·공통 지침의 해시와 허용 행동을 `runtime`에 표시합니다. 파일이 업데이트돼도
  기존 MCP 프로세스를 새 버전으로 오인하지 않습니다.

### Migration and limits

- MCP의 `advance_goal`은 `goal`로 바뀌었습니다. 서버를 다시 연결하고 새 tool schema를 읽어야 합니다.
- 새 CLI 예: `odeduck goal "사람들이 잘 모르는 흥미로운 사실을 발견하고 출처를 확인해주세요" --review-with codex`
- MCP 검토 설정: `odeduck mcp --review-with codex`. 연결된 host와 지정한 검토 제공자에 선택 근거가 전달됩니다.
- 인증키 보호·근거 크기 제한·별도 검토·완료 기준은 유지합니다. 독립 CLI의 자동 신청, 프로세스 간 재개,
  INTENT.md 전체 목표의 범용 자율 완주가 완료됐다는 의미는 아닙니다.

## [0.19.1] - 2026-09-16

로그인 상태 확인과 자동 활용신청 흐름을 개선하고, 사용자용 Agent Skill과 확장 가능한 개발 지침을 정리했습니다.

### Fixed

- `login`은 저장된 세션을 먼저 검증하고, 유효하면 브라우저를 다시 열지 않습니다.
  활용신청용 headless 브라우저도 저장된 세션을 확인한 뒤 시작합니다.
- `status`는 세션 없음·만료 시 실패 상태를 반환합니다. 포털 통신 장애와 페이지 형식 변경을
  로그인 실패로 바꾸지 않으며, `applications`도 원래 오류를 보존합니다.
- MCP 가이드와 사용자용 Skill은 신청 전에 로그인·기존 승인 상태를 확인하도록 안내합니다.
  오류 응답에 동반된 빈 신청 목록을 미신청 상태로 해석하지 않고, 로그인 후 원래 작업을 이어갑니다.

### Added

- 설치 가능한 `odeduck` Agent Skill을 제공합니다. 보고·비교·계산은 `solve` / `advance_goal`로,
  개별 데이터 조회는 검색·검사·신청·호출로 연결합니다. 실행 조건은 설치된 CLI/MCP에서 확인합니다.
- `catalog validate-release --snapshot`으로 배포 카탈로그를 로컬 설치 상태 변경 없이 검사합니다.
  별도 `Catalog refresh` 작업은 검증된 카탈로그만 독립적으로 발행합니다.

### Changed

- 사업 검증·데이터 설계용 Skill은 짧은 진입 문서와 작업별 상세 문서로 나눴습니다.
  새 기능의 지침·실행 계약·평가 자료를 추가할 위치를 명시하고, 특정 제품 버전에 고정하지 않습니다.
- README를 한국어 사용자 중심으로 정리하고, 오데덕을 공공데이터 탐색부터 실행까지 연결하는
  오픈소스 플랫폼으로 소개합니다. 실데이터로 확인한 공개 파일·활용신청 사례를 홍보 문서에 담았습니다.
- 코드 릴리스는 검증된 기존 카탈로그를 재사용합니다. 체크섬·구조·제공형 범위·대표 검색 질의를
  다시 검사하고, 수집 날짜와 압축 파일은 보존하며 출처 태그·해시를 `catalog-source.json`에 동봉합니다.
  카탈로그 재사용은 최신 데이터 수집을 의미하지 않습니다.

목표 실행의 기존 지원 범위와 승인 조건은 유지됩니다. `solve` 내부 자동 활용신청이나 범용 목표 완주가
완료됐다는 의미는 아닙니다.

## [0.19.0] - 2026-09-09

Start with a goal, inspect the actual sources, execute bounded analyses and review
selected supporting evidence through the same CLI/MCP engine. Goal execution and
model review are experimental: this release does not establish general autonomous
goal completion, canonical entity identity, causal claims or field verification.

### Added

- Source-cited goal explanations through the shared CLI/MCP engine distinguish
  required source dates/definitions/limits from engine-written execution notes.
  Exact authorized packet-cell citations and a separate finding per explanation
  accompany the result; missing or unsupported explanations cannot complete a goal.
  Corrections retain execution/review history and expiry discards the draft prose.

- Goal analysis review reuses already-disclosed original XLSX cells across verified
  overlapping observations, without another disclosure or broader authority.
  Analysis v3 carries one packet collection with context references and cell
  attribution; conflicting provenance/values fail, and repackaging cannot buy
  another review. Comparison context carries its recipe once and references
  already-included original metadata, preserving complete provenance within the
  unchanged review limit. Source-report v1 and historical review archives stay unchanged.

- Local `sample.compare` through the shared CLI/MCP goal engine compares explicit
  keys and numeric measures from two retained original revisions. Exact decimal
  checks preserve duplicates, discrepancies and both unmatched sides. Selected
  computed summaries can support interpretation review without replacing source
  records, changing result roles or approving identity, applicability or coverage.

- Registered monthly FILE export through the shared CLI/MCP goal `sample` path,
  with typed period/registration/province/age choices, credentialless no-redirect
  form POSTs and complete CSV scan provenance. Publisher rows and selected-age
  columns stay original; source applicability and goal completion remain separate.

- Registered supporting HTML documents in FILE inspection and goal `sample`
  (`delivery:document`), with credentialless exact-origin acquisition, selected
  original DOM addresses and page/text hashes. Explicit evidence disclosure and
  `composition.support` carry document context into review; documents cannot
  become computational data or certify applicability or population coverage.

- Additional opt-in full-scope goal review (`solve --review-full-scope`, MCP startup
  `--review-goal-full-scope`), requiring existing analysis/disclosure authorization.
  Complete CSV retention or exact XLSX rectangle acquisition enables review, not
  population approval. Every original source needs a separately cited scope finding;
  missing evidence, truncated selections and unsupported acquisition types remain incomplete.

- Optional `composition.support` links already-disclosed evidence from another
  original observation to proposed interpretation targets in analysis review.
  Exact packets and acquisition provenance are preserved; support does not change
  calculations, satisfy required roles or certify applicability or population scope.

- Bounded portal FILE history discovery and exact edition selection through CLI,
  MCP and goal inspection. Historical requests retain edition-specific metadata
  and acquisition provenance, reject latest-file fallback and preserve old
  observations across reinspection. Listing versions grants no ledger verification.

- Optional `composition.reportUnmatched` projects selected excluded source fields
  into a separate goal result table, retaining stage-local record addresses and
  missing/null distinctions. It shares result limits, does not change calculations,
  and requires selected evidence before analysis review.

- Already-disclosed same-file header/context evidence in opt-in goal analysis
  review, pinned to source content and contract revisions. Context keeps its
  selected cells, original addresses and acquisition request separate from
  computational sources; file association is not proof of meaning or identity.

- Stage-local unmatched record addresses in goal join metrics, including empty
  joins, for bounded evidence reading and replanning. Relational review now also
  requires disclosed comparison fields for excluded direct records and replays
  exclusion metrics; unrelated excluded values remain private.

- Bounded exact value-set selection (`sample.whereIn`) for full direct CSV scans,
  preserving source record positions and separate scanned/matched/retained coverage.
  Selection order cannot bypass acquisition replay limits, and both review kinds
  require selected evidence for predicate fields. Development calibration can
  now acquire inspected sources and check unchanged independent records before review.

- Additional opt-in review of typed relational calculations via CLI
  `--review-analyses` or MCP startup `--review-goal-analyses`. Local replay and
  original record participation bind already-disclosed result values; separate
  relation, period, measurement and coverage findings accompany goal/output checks.
  Source-report authority does not enable this scope. Review budgets and canonical
  evidence deduplication are shared; spatial, causal and hypothesis approval remain unsupported.

- Source-grain aggregation of retained observations before cross-source joins via
  goal `sample.reduce`. Exact sums, contributing-record groups, source revisions,
  original-period checks and shared budgets survive CLI/MCP execution. Computed
  groups remain distinct from publisher records and do not acquire source-report approval.

- Opt-in, separately invoked model review for bounded source-field reports via
  CLI `--review-source-reports` or MCP startup `--review-goals-with`. Original-goal
  fit and every output's source support are assessed separately against already
  authorized evidence; qualified completion carries reviewer/method/input/execution
  provenance. This is not field verification or approval of joins, calculations,
  population claims or hypotheses. Default-off disclosure and three-review limits apply.

- Native STD inspection through CLI/MCP, plus bounded CSV, ZIP-member and exact
  XLSX-rectangle readers with source hashes, original positions and explicit limits.
- Optional, recipient-bound selected evidence for experimental goal planning:
  CLI `--share-evidence` requires one explicit agent; MCP disclosure is fixed by
  server startup `--share-goal-evidence`. Original record addresses, exact values,
  missing/null states, cumulative disclosure budgets and session expiry are retained.
  Default planning remains value-free; evidence access is not semantic approval.
- Experimental shared goal-based discovery and bounded composition via CLI `solve`
  and MCP `advance_goal`, with required-role/output checks, source-record lineage,
  typed FILE/STD acquisition, explicit retries and versioned scope-label comparison.
  Candidate artifacts remain distinct from goal completion; general semantic
  approval and durable goal resumption are not implemented.

### Fixed

- Keep frozen vocabulary hashes identical across platform checkouts.
- Discard retained goal values before returning acquisitions that finish after
  session expiry, including source failures and cancellation.
- Reject malformed UTF-8 before decoding goal-planner decisions, and return
  bounded errors for oversized comparison numbers and result tables without panics.
- Continue experimental goal planning after `review_required` within the original
  contract, disclosure policy, budgets and expiry. Pin evaluations to execution
  revisions and clear stale current results before a replacement execution.
  Restarting the planning loop no longer refills its one replay correction.
- Share semantic-search policy across CLI and MCP, keeping degraded retrieval
  visible and preserving the connection limit through progressive discovery.
- Strengthen credential isolation at the shared REST and LINK response boundaries;
  withhold unsafe responses without creating replacement source observations.
- Preserve empty CSV strings instead of inventing nulls; keep STD reads bound to
  the first-party response and reject ambiguous JSON object members.
- Allow ordinary single-source projection and aggregation through the shared goal
  executor; remove the spatial-only zero-join restriction and unexecuted join explanations.
- Rename the experimental goal artifact state from `sample_joined` to `sample_executed`
  for all current operations. Historical diagnostics retain their original state;
  this does not change semantic approval or CLI completion requirements.
- Reject lossy Unicode decoding in native STD schema/row JSON before retaining
  source identifiers. Preserve valid replacement characters and surrogate pairs.
- Describe only executed key/measurement operations and preserve the conditional
  source coverage of nearest-record calculations in goal evidence explanations.
- Preserve original CSV empty strings in nearest-derived evidence and artifacts.

### Changed

- Share one engine-owned goal planning guide across CLI prompts and the MCP
  resource; remove duplicate operator instructions and obsolete join requirements.

## [0.18.0] - 2026-09-05

### Added

- Record evidence for cross-domain connections in a local, append-only ledger,
  including the datasets, identifier fields, provenance, sample overlap and join
  expansion used to support a decision.
- Verify sample claims against recent `call_api` profiles in the same MCP session,
  with delivery-, operation- and request-bound receipts that never persist raw
  response values.

### Changed

- Require explicit expected-key mappings, consistent count aggregates, safe
  data.go.kr provenance URLs and delivery-compatible evidence records.
- Keep read-only empty-ledger queries side-effect free and bound receipt memory;
  preserve ambiguous or damaged JSONL tails instead of deleting evidence.

### Fixed

- Prevent fabricated sample metrics, credential-bearing provenance and
  whitespace or ordering variants from bypassing validation or idempotency.
- Make ledger locking, concurrent append, cancellation, cross-platform builds
  and profile evidence hashing deterministic and test-covered.

## [0.17.2] - 2026-09-04

### Changed

- Adopted the stable black-glasses Odeduck logo and regenerated the social and
  launch artwork from the same source.
- Shortened the README around the product problem, a concrete cross-domain
  example, quick start, measured proof and safety boundaries.
- Kept the original no-glasses cabinet animation as the README hero and moved
  experimental video variants out of the public assets.

### Fixed

- Updated the README, launch kit and installer examples to point to v0.17.2.

## [0.17.1] - 2026-09-04

### Fixed

- Align the deterministic lexical release gate with its documented contract:
  retain exact and cross-domain term checks, while leaving broad intent such as
  “cheap investment property” to agent-planned or semantic discovery instead of
  assuming an undocumented synonym mapping.

## [0.17.0] - 2026-09-04

### Changed

- Introduced 오데덕 as the product character and renamed the CLI, MCP server,
  repository, Go module, configuration root and release assets to `odeduck`.
- Removed unreleased compatibility binaries and legacy identity fallbacks so
  installations expose one unambiguous command.
- Extended `docs/brand/brand.json` as the canonical source for the display name,
  command, repository, module path and configuration directory, with CI checks
  for identity drift.
- Retry transient transport failures while resolving the official monthly
  catalogue download contract, preventing a single portal dial timeout from
  aborting an otherwise valid release.
- Rewrote the opening story around finding a missing sock by looking across
  everyday contexts, then carried that behavior into cross-domain public-data
  discovery and evidence notes.
- Credited Steve Jobs's 2005 Stanford commencement address for the
  “connecting the dots” framing and separated that source from 오데덕's
  evidence-first application of it.

## [0.16.2] - 2026-09-04

### Added

- Added an opt-in high-trust discovery mode that requires semantic retrieval and
  fails with an actionable recovery hint instead of silently relying on keyword
  fallback results.
- Added bounded XLSX worksheet inspection, including shared and inline strings,
  merged multi-row headers and schema evidence for FILE datasets.

### Changed

- Made geographic title relevance win over description noise even when results are
  ranked by recency, improving cross-domain discovery for regional questions.
- Reframed the product story around finding the missing context across unrelated
  public-data domains, with a sourced before-and-after workflow diagram and a
  reproducible four-dataset Jeju example that keeps unverified joins explicit.

### Security

- Stream and bound XLSX workbook, relationship, worksheet, merge and shared-string
  metadata so crafted public files cannot amplify into unbounded memory or CPU work.
- Corrected release configuration ownership coverage for the GoReleaser file and
  repository rulesets.

## [0.16.1] - 2026-09-03

### Changed

- Reframed the README around the everyday problem of testing a small-business idea
  without knowing official public-data terms, while preserving the doorway character
  and existing brand mark.
- Clarified where existing public-data MCPs still hand work back to people and showed
  the real REST, FILE and LINK paths without implying that oddsock makes the final
  business decision.
- Added a reproducible, no-login first-run example plus GitHub and LinkedIn launch
  artwork that preserves the existing character mark.
- Made the macOS/Linux and Windows installers fall back to public GitHub downloads
  when the GitHub CLI is absent or unauthenticated, while retaining private-preview
  support for authenticated contributors.
- Added a current architecture map and a manually dispatched anonymous launch smoke
  test that verifies the public repository, release assets, installer, catalogue and
  first no-login search before promotional links are distributed.
- Replaced the stale pre-rename video brief with the current rainy-season cafe demo
  and marked its old Higgsfield job IDs and render as non-publishable records.

### Security

- Added a redacted full-history Gitleaks check to CI, with exact-fingerprint ignores
  for reviewed test fixtures and protocol examples so new findings still fail.
- Ship checksummed installer scripts as versioned release assets, with hermetic
  fallback and checksum-rejection tests on Linux and Windows.

### Community

- Added contribution, security and conduct policies, structured issue forms, a
  pull-request checklist, funding metadata and monthly dependency updates.
- Removed paused local-tracker scratch documents from the public tree; their history
  remains recoverable in Git while GitHub Issues stays the canonical tracker.

## [0.16.0] - 2026-09-02

### Changed

- Reframed the README around oddsock's quiet doorway character and a single-line
  natural-language question, with concise proof points for discovery, inspection,
  application and first-call workflows.
- Replaced the meerkat mark with a transparent doorway-character SVG and matching
  2048px PNG, including a light keyline that stays legible on dark GitHub themes.
- Restored authenticated private-repository installation, source-install catalogue
  bootstrap and legacy Homebrew/Windows upgrade guidance.

### Security

- Documented when standalone discovery sends a goal to a logged-in Codex, Claude,
  Gemini or Cursor process, including sensitive-input and untrusted-metadata bounds.

## [0.15.0] - 2026-09-02

### Changed

- Renamed the canonical repository, Go module, CLI binary, release archive,
  configuration root, MCP server and guide URI to `oddsock`.
- Kept `opendatactl` and `gongctl` as deprecated compatibility binaries. The
  canonical command reuses either former configuration root when it contains
  login state, keys or a catalogue, and logout cleans all three roots.
- Installers now prefer `ODDSOCK_*` settings and oddsock release assets, then
  fall back through the former `OPENDATACTL_*` and `GONGCTL_*` contracts for
  version-pinned upgrades.
- Pull-request CI now validates the GoReleaser configuration and builds only the
  native runner target. Full six-target packaging remains a mandatory release
  gate, avoiding 18 redundant cross-builds on every ordinary change.

## [0.14.0] - 2026-09-02

### Added

- Added one delivery-neutral `inspect_dataset` workflow for REST, LINK and FILE
  nodes. FILE inspection can resolve provider assets and observe bounded CSV/DBF
  schemas; API inspection now exposes fact-level provenance.
- Release builds now publish a checksummed official catalogue snapshot that the
  macOS/Linux and Windows installers validate and install atomically.
- Public monthly catalogue streaming and a release-only official-file+web
  composite make the prebuilt reproducible without an institutional API key.
- A reviewed release-search golden set now protects representative direct and
  natural-language discoveries from catalogue or ranking regressions.
- Added the `oddsock` public brand and one-sock meerkat mark. Brand name,
  tagline and asset path are generated from one checked configuration while the
  `opendatactl` command and compatibility contracts remain unchanged.

### Changed

- Catalogue sync now prefers the documented data.go.kr bulk API and joins its
  logical dataset, OpenAPI-operation and file-version lists. An explicit web
  Adapter remains available when the bulk API is not approved.
- Official snapshots retain REST/LINK operations, request-variable names,
  approval modes and FILE co-representations. Portal HTML is a labelled fallback
  only for facts the machine interfaces omit, such as required/sample parameter
  details and concrete file asset identifiers.
- Every catalogue hit now points to `inspect_dataset`, preserving the compact
  search → inspect → call progression across delivery types.
- API+FILE co-representations now expose both contracts by default, with an
  explicit `delivery=api|file` selector and a FILE detail handoff even when API
  remains the primary service type.
- The redesigned combined API+FILE page, referenced official ODCloud Swagger,
  and the portal's current individual-account application redirect are now
  supported.
- Automatic refreshes preserve a broader existing composite snapshot when an
  upstream fallback would silently replace it with a narrower catalogue.
- FILE observation streams GET and POST assets through bounded temporary files,
  avoiding the ordinary 32 MiB in-memory response limit while retaining archive
  entry, expanded-size and total-download guards.
- Composite snapshot builds retry bounded transient network timeouts at each
  source while parser/schema drift still fails immediately and loudly.

### Safety

- Release coverage gates require API, FILE, REST, LINK and official-contract
  minimums, preserve at least 50,000 API+FILE alternatives, and cap unknown
  types; a high total row count alone cannot pass.
- Prebuilt installation rejects malformed/non-official snapshots and upgrades a
  newer but narrower web/API-only local snapshot while preserving a newer,
  equally complete official snapshot.
- Bulk-only catalogue metadata cannot trigger a credentialed API call until a
  detailed first-party or official Swagger contract proves the invocation;
  cancellation is propagated and large FILE streams use a bounded ten-minute
  timeout instead of the short metadata timeout.
- Account-wide catalogue credentials are pinned to the documented
  `https://api.odcloud.kr` origin. Test portal overrides cannot receive them and
  credentialed catalogue requests never follow redirects.
- Installers checksum and structurally preflight the optional prebuilt catalogue
  with the staged binary before replacing an installed binary.
- The release baseline now uses Go 1.26.6 and patched `x/net`/`x/text`
  dependencies; CI and tag builds run `govulncheck` before packaging.

## [0.13.0] - 2026-09-01

### Added

- Discovery now indexes both OpenAPI and FILE catalogues by default, expanding
  the locally searchable snapshot to 95,951 current portal entries. FILE hits
  expose their official detail page, declared formats, available
  representations, view demand and a capability-specific next action without
  pretending they are immediately callable APIs.
- Planned and hybrid discovery return a bounded `connectionOptions` pool with up
  to three real datasets per complementary role. Agents can compare alternative
  cross-domain combinations before explicitly selecting the small set of
  candidate connection cards that merit schema and value-level verification.
- Added reproducible broad-catalog, semantic-search and distribution research,
  including measured full-build and incremental-refresh resource costs for the
  current 95k-entry catalogue.

### Changed

- `catalog sync` now defaults to `ALL`; `--type API` and `--type FILE` remain
  available for deliberately narrower snapshots. `--if-stale` upgrades a fresh
  legacy API-only snapshot instead of incorrectly skipping the first ALL sync.
- Semantic index format v2 stores per-document hashes, model dimensions and an
  embedding recipe version. `semantic-build` reuses unchanged vectors, migrates
  an exact v1 index without embedding, and automatically rebuilds incompatible
  or changed indexes instead of requiring manual cache deletion.
- Hybrid retrieval builds connection choices from its expanded fused candidate
  pool while keeping the visible result page and final connection cards bounded.
- Planned and semantic retrieval still score every eligible catalogue row but
  retain only the exact top-ranked candidates as `Hit` values. This removes
  per-axis 95k-result arrays without changing exhaustive top-K ordering.

### Fixed

- API and FILE representations sharing a portal PK are merged without losing
  the more specific REST/LINK contract, file formats, demand signals or either
  representation label.
- FILE popularity is ranked by portal views when utilization-application counts
  are unavailable, preventing useful download datasets from clustering at an
  artificial zero-demand tie.
- Semantic cache loading rejects oversized, structurally inconsistent,
  dimension-mismatched and non-finite vector data before it can be reused.

### Safety

- FILE discovery remains inspection-only: `call_api` is not advertised until a
  real invocation contract exists. Connection options remain explicitly
  unverified and require column, coverage, grain and sampled-key evidence before
  a join or business claim can be promoted.

## [0.12.0] - 2026-09-01

### Added

- Added a real LINK provider adapter seam and evidence-backed reference
  implementations for SafetyKorea, VWorld, FoodSafetyKorea and Seoul Open Data
  Plaza. Together they cover the three providers found in 56% of the top-50
  demand sample plus the product-safety reference contract.
- Contracts now expose a stable `adapterId`, integer `adapterRevision` and, when
  proven by the publisher URL, `providerServiceId`. Provider documentation
  version and `verifiedAt` remain separate so source updates and matcher changes
  are not conflated.
- Added 11 live canaries across legacy/current URL shapes and Seoul's separate
  general/metro credential scopes. `doctor --adapters-only` runs these checks
  without login or a browser.
- Added a weekly GitHub Actions drift monitor that opens or updates a canonical
  issue when a canary changes or a contract exceeds the 180-day verification
  window, plus an adapter contribution/maintenance guide and official-source
  research record.
- Added provider-scoped credential lifecycle commands:
  `provider-key set|status|delete`. Secrets are accepted through hidden terminal
  input or stdin, never as command arguments or MCP fields.
- Added typed LINK invocation behind the existing `call --pk` and MCP `call_api`
  surface: SafetyKorea's five certification/recall operations,
  FoodSafetyKorea's service-specific official parameter-table inspector, and
  VWorld data, address, search, WMS and WFS families.
- Added copyable matcher, typed-operation registry and fail-closed contract-test
  templates, plus a fixed before/after search evaluation covering eight
  natural-language scenarios and the 50 highest-demand LINK datasets.

### Changed

- Known-provider matching now uses exact official origins, path families,
  allowlisted single-value queries and validated provider service IDs. Similar
  hosts, apex redirects, unknown paths, unknown Seoul OA identifiers and
  ambiguous queries fall back to `inspection_required`.
- Credential scopes now identify the actual provider API prefix rather than a
  broad host. Seoul general and real-time subway keys are classified separately;
  both remain non-invokable because the official endpoints are still HTTP.
- The provider registry remains inside the single Go module while adapters share
  one binary and release cycle. Its one-method interface and fixture contract
  preserve an extraction seam if independent packages or runtimes are needed.
- `catalog search`, `catalog discover` and MCP `catalog_search` now include LINK
  datasets by default so 40% of the catalogue is not silently hidden. Use
  `--rest-only` or `restOnly=true` only for an explicit portal-REST-only search.
- CLI and MCP now share one dataset caller: it describes a PK once, validates the
  advertised operation, resolves only the matching credential scope, and
  dispatches REST or an implemented external provider without accepting raw
  external endpoints.
- Distribution now matches the repository's private visibility: install scripts
  use an authenticated GitHub CLI session, releases remain private, and public
  Homebrew tap publishing is paused instead of emitting unusable private URLs.

### Fixed

- `describe` now surfaces every VWorld parameter accepted by the typed caller;
  provider operation metadata and request validation are generated from one
  registry so they cannot drift into contradictory schemas.
- VWorld 2D contracts bind nine reviewed guide service IDs to their exact
  published `data` codes and inject them automatically. Unknown service IDs are
  non-invokable, and the provider's not-yet-available `GetFeatureType` operation
  is no longer advertised.
- `logout` attempts every credential cleanup even when portal cleanup or one
  provider file fails, then reports the combined errors instead of silently
  leaving later provider keys on disk.
- Known LINK contracts now give capability-specific next actions: request access
  for implemented callers, use the official provider directly when no caller is
  implemented, and choose another dataset when credential transport is unsafe.
- Repeated FoodSafetyKorea calls reuse a bounded five-minute, revision-aware
  request-schema cache instead of downloading and parsing the same official
  parameter table before every data request.
- External HTTP-200 responses now require provider-specific success envelopes;
  FoodSafetyKorea/VWorld XML errors and OGC exception documents can no longer be
  mistaken for successful calls.
- `logout` clears provider keys and interrupted atomic-write fragments from both
  current and `gongctl` compatibility roots. Provider files use a protected
  current-user/SYSTEM DACL on Windows instead of ineffective POSIX mode bits.

### Safety

- External provider calls require exact HTTPS hosts and path prefixes, reject
  redirects, bound response size and request values, validate provider-specific
  operations/enums/page limits, and interpret errors embedded in HTTP 200 bodies.
- Header, query and path credentials are redacted in raw and escaped forms.
  Provider credential files are atomically written as Unix `0600` or a protected
  current-user/SYSTEM Windows DACL; `logout` clears them with the data.go.kr
  session state.
- Seoul general and real-time subway contracts remain discoverable but are
  `blocked_insecure_transport` because their official invocation endpoints do
  not currently provide verified HTTPS.

## [0.11.0] - 2026-09-01

### Added

- **LINK datasets now lead somewhere actionable.** `describe` and
  `describe_api` resolve the publisher starting point hidden behind the current
  data.go.kr button and return a structured handoff instead of an unexplained
  empty specification.
- Handoffs expose their provider host, trust and safe-fetch policy, current
  state, next action, and a structured failure when the portal lookup cannot be
  completed. The first evidence-backed provider contract covers SafetyKorea's
  product-safety OpenAPI documentation, separate application, and scoped
  `AuthKey` requirement without claiming that invocation is implemented.
- `doctor` now has an independent LINK canary that detects portal resolver
  drift, provider-contract downgrade, and contracts that have not been
  re-verified within 180 days.

### Changed

- LINK remains inside the compact `catalog_search → describe_api → call_api`
  workflow, but it is now an explicit external-provider branch. LINK responses
  never expose call-shaped operations, and both CLI and MCP invocation reject
  them until a provider adapter is deliberately implemented.
- Known provider contracts match an exact HTTPS origin and verified wire path.
  Unknown hosts and unverified paths stay discoverable with
  `inspection_required` rather than receiving an inferred contract.
- Publisher pages are marked untrusted and require a fetcher that validates DNS
  destinations and every redirect hop. Agents are instructed to stop when no
  such fetcher is available and to treat external page content as data, not
  instructions.

### Fixed

- Restored LINK URL resolution after the KRDS redesign moved the target from a
  labelled HTML row to the portal's `selectApiLinkUrl.do` lookup.
- The portal lookup no longer follows redirects, and handoffs reject obvious
  local, private, link-local, credential-bearing, non-HTTP, and ambiguous
  numeric-literal targets before surfacing a URL.

## [0.10.0] - 2026-08-31

### Added

- **Bounded cross-domain connection discovery.** `catalog discover` and MCP
  `catalog_search` can now separate a natural-language goal into unique data
  roles, inspect actual first-pass results, retrieve complementary Bridge nodes,
  and return at most three explicitly selected Anchor→Bridge candidates.
- Connection cards explain the proposed edge kind and keys, incremental value,
  metadata evidence, claim boundary, and evidence still required. Search never
  labels a connection verified and returns an explicit abstention when no
  selection passes the contract.
- `call --profile-field` and MCP `call_api.profileFields` return bounded raw-value,
  path, null, distinct, and duplicate evidence for up to eight response fields.
  This helps a host compare common slices without storing API responses or
  pretending that a field-name match proves a join.

### Changed

- Connection discovery uses a post-retrieval precision gate: a model must choose
  a real PK from the current result page and explain why its metadata supports
  the candidacy. The server binds role, incremental value, edge kind, expected
  keys, and proxy transform to the retrieved hit instead of trusting the selector
  to rewrite them. Search rank alone can no longer create a card.
- The MCP surface keeps the existing search → describe → call tool types. New
  structured `axes`, `anchorPks`, `bridgeSelections`, and `maxConnections` fields
  are additive, while existing `concepts` callers keep their previous behavior.
- Discovery roles and cards are capped and deduplicated; `maxConnections` is now
  honestly bounded to three. Optional Ollama remains a recall aid rather than a
  connection-verification authority.

### Safety

- Bridge selections outside the current hits, selections without metadata
  evidence, duplicate roles, and incomplete join hypotheses are rejected.
- Anchor selections must also be present in the current result under the
  original anchor role; an arbitrary catalog PK cannot be relabelled as one.
- JSON response profiling preserves integers larger than JavaScript's safe
  integer range, avoiding silent corruption of numeric identifiers.
- Profiling no longer merges identically named leaves from different response
  paths, and scalar arrays are counted under their owning field.
- Post-retrieval agent prompts mark publisher metadata as untrusted, disable
  provider tools, use an empty workspace, and receive a minimal environment
  instead of inheriting unrelated process secrets. Cursor remains available for
  initial planning but abstains before untrusted metadata because its current
  ask-mode sandbox still allows reads outside the workspace.
- Candidate cards state coverage limitations and keep business success,
  causality, schema compatibility, and sampled value overlap outside the search
  layer's claims.

## [0.9.0]

### Added

- **OpenDataCTL is the new product and command name.** The name spells out the
  product's job: an AI control plane for Korean open data, connecting natural-
  language discovery, specification inspection, utilization application,
  approval status, credential injection, and the first live API call.
- Release archives contain both `opendatactl` and a `gongctl` compatibility
  binary. Legacy `gongctl_*` archive names also remain available for saved v0.8
  macOS/Linux installers and explicitly version-pinned Windows installers. An
  unpinned saved v0.8 Windows script must be replaced by the current installer.
  The old `GONGCTL_VERSION` and `GONGCTL_OLLAMA_URL`
  environment variables and `gongctl://guide` MCP resource remain supported
  during the transition.

### Changed

- The Go module, GitHub repository references, release archives, installer,
  Homebrew cask, MCP implementation identity, user agent, command help, and
  current documentation now use `github.com/JungHoonGhae/opendatactl` and the
  `OpenDataCTL` brand.
- Fresh installations store state in the operating system's standard
  `opendatactl` configuration directory. Existing users continue using their
  `gongctl` directory in place, so login cookies, API keys, catalogues, and
  semantic indexes are neither copied nor lost.

### Migration

- Replace `gongctl` with `opendatactl` in shell scripts and MCP configuration.
  The old command remains functional in v0.9, but new integrations should use
  `opendatactl`.
- Go installations must use
  `go install github.com/JungHoonGhae/opendatactl/cmd/opendatactl@latest` because
  the module path follows the renamed repository.

## [0.8.0]

### Added

- **Goal-based public-data discovery** with `catalog discover` and MCP
  `catalog_search`. Codex, Claude Code, Gemini CLI, or Cursor Agent can turn an
  everyday goal into distinct opportunity axes; deterministic catalogue search
  then explores all 11,902 OpenAPIs without sending the catalogue to the model.
  Optional Ollama/EmbeddingGemma vectors recover differently worded candidates
  without making a model server or vector database mandatory.
- **A progressive agent workflow that closes the access gap:**
  `catalog_search → describe_api → (apply when needed) → call_api`. The application
  tool is now presented as the explicit 2.5-stage bridge rather than a buried
  account helper, so an agent can inspect approval terms, submit the real portal
  form, confirm approval, reuse the account key, and make the first live call.
- **Reproducible search and competitor research.** Ten natural-language queries
  improved top-10 precision from 0.36 lexical to 0.78 with model-planned hybrid
  search, while opportunity-axis diversity rose from 1.2 to 3.7. A primary-source
  audit of public alternatives records the defensible positioning: search/detail/
  call MCPs exist, but the surveyed implementations leave utilization application
  and approval to the user.
- **Sliding session refresh.** Authenticated HTTP reads use a cookie jar across
  redirects and persist a rotated data.go.kr session only after the requested
  account page is verified as authenticated. Active use can therefore extend a
  portal session without leaving Chrome open; absolute SSO expiry still requires
  `gongctl login`.

### Changed

- **The 2026-08 data.go.kr redesign is supported end to end.** KRDS search results,
  account application lists, multi-operation detail pages, approval rows, and the
  application success response have fixture-backed parsers. Four new APIs were
  submitted, automatically approved, and called on a real account: Onbid bid
  results, Nara procurement notices, wholesale-market auctions, and SME support
  announcements.
- The README now leads with the four user bottlenecks gongctl removes: exact keyword
  guessing, manual specification triage, portal application/approval work, and
  hand-written authenticated calls. Integration instructions cover Codex, Claude,
  Gemini, Cursor, and optional Ollama without implying that consumer subscriptions
  are generic model API credentials.

### Fixed

- data.go.kr's broken TLS 1.3 path no longer prevents portal access. The verified
  TLS 1.2 workaround is scoped to data.go.kr transports and the dedicated browser;
  unrelated API endpoints retain normal TLS negotiation.
- `doctor` no longer reports a portal markup drift when an expired session sends
  the key URL to the generic public homepage. Both application and key checks now
  classify that state consistently as `gongctl login` required.
- Exact lexical matches are protected from semantic reranking, mandatory request
  variables are preserved across redesigned detail layouts, and application success
  is confirmed from both the JavaScript dialog and the account list fallback.
- Account-wide credentials now stay behind a stricter boundary: MCP no longer
  returns the service key, calls upgrade and restrict key injection to the official
  `https://apis.data.go.kr` gateway, response bodies and catalogue result counts are
  bounded, and untrusted dataset identifiers are validated before portal navigation.
- Agent auto-selection falls through installed but unavailable CLIs within one
  three-minute budget, sends goals over stdin rather than process arguments, and
  requires the real portal purpose category for every application.
- Headless application browsers use isolated ports/profiles, are reaped on every
  exit path and on signals, and leave a recoverable marker so `logout` can clean up
  a browser left by an ungraceful process exit. Application pagination now works in
  both cookie-HTTP and live-browser modes without returning duplicate pages.
- Session operations use a cross-process advisory lock, so separate Codex, Claude,
  Gemini, Cursor, CLI, and MCP processes cannot race while the portal rotates the
  shared cookie. Local Chrome debugger probes are time-bounded as well.
- Catalogue and semantic snapshots are fsynced and atomically replaced; release
  tags independently run module, vet, test, and build gates before publishing.

## [0.7.0]

### Added

- **`describe` hands over the publisher's address for LINK datasets** (`linkUrl`).
  It previously said the spec lives on the publisher's site and the portal cannot
  help, while the portal was displaying that very URL a row away — every LINK dataset
  sampled (70/70) carries it. An agent that cannot get there guesses parameters
  instead, so the address is now surfaced and named in the note.

  gongctl does not follow it, and the note says why: the publishers are a long tail —
  39 distinct hosts across 70 sampled datasets, the largest 13% — each with its own
  registration, key and spec format. There is no single portal to support that would
  unlock the LINK 40%. The note also states that gongctl's account key does not work
  there, because "the spec is at this URL" otherwise reads as "and your key will
  authorise it".

## [0.6.0]

### Added

- **`call --wait` (MCP `waitSeconds`) waits out the gateway propagation.** An
  application is granted the instant it is made and the API still answers 403 for
  minutes — 7 to 10 in every run measured here. Previously the only handling was an
  error message asking the caller to retry, which put a timed retry loop in every
  agent and script that uses this, over behaviour belonging to the portal. Now the
  request is repeated once a minute until it answers or the wait runs out.

  The 403 became its own sentinel, separate from a rejected key, because the two
  demand opposite responses: propagation is fixed by repeating the identical request,
  a rejected key never is. Only propagation is retried — a bad key or malformed
  request still returns on the first attempt rather than being buried under a
  ten-minute wait. Running out of time is reported as "not propagated yet", with the
  elapsed time and attempt count, so a caller knows to ask again rather than re-apply.
  Capped at an hour (the portal's own ceiling); MCP caps at five minutes, since a
  tool call that blocks for an hour reads as a hung agent.

## [0.5.0]

### Added

- **`describe` surfaces the portal's 심의유형** as `approval{dev, ops, raw}` — whether
  an application is granted automatically or waits for a person at the publishing
  agency. `dev` is the stage gongctl's applications go through and decides whether a
  key arrives immediately; `ops` says what a later move to production would face. A
  missing row reports nothing rather than "automatic", and wording the parser does
  not recognise is kept verbatim instead of being read as auto-approved — assuming
  automatic is the answer that leaves a caller waiting on approval that is not coming.

### Changed

- **A known limitation from 0.1.0 was overstated and is withdrawn.** It said only
  auto-approved applications work and 심의 datasets cannot be driven to approval,
  which reads as a class of datasets gongctl cannot handle. In a random sample of 90
  catalogue entries, none required review at 개발단계 — the stage gongctl applies
  through. 57 carried the row (all 자동승인 at 개발단계, 16 of those 심의승인 at
  운영단계) and 33 had no row, being LINK datasets with no application path here
  anyway. The review gate is real but sits at 운영단계, which gongctl does not do; as
  written, the limitation would have talked users out of datasets that apply fine.

## [0.4.0]

### Added

- **`call --pk` looks the endpoint up instead of you typing one** (MCP `call_api`
  takes `pk`/`op`). Endpoint paths are not guessable —
  `HeatWaveCasualtiesRegion/getHeatWaveCasualtiesRegionList` cannot be derived from
  "지역별 폭염 인명피해" — and a wrong one answers 500 or 404 rather than saying it does
  not exist, so it reads as a broken API instead of a typo.
- **Required request variables are checked before the request is spent.** Omitting
  one makes data.go.kr answer with an *empty result rather than an error*, which is
  indistinguishable from a dataset that genuinely has no matching rows. Required-ness
  is read by prefix, because the embedded Swagger document says 필수/옵션 while the
  rendered HTML table says the portal's own 필/옵 — a check written against one
  vocabulary silently passes everything described by the other. Parameters the portal
  never documented block nothing.

### Fixed

- **`describe` no longer double-counts operations.** Some pages render each 상세기능
  twice — a desktop table and a mobile one — so a one-operation dataset reported two
  identical operations, which surfaced as an ambiguous choice whose two alternatives
  were the same call. Byte-identical operations are collapsed; operations sharing an
  endpoint but documenting different variables are kept.

## [0.3.0]

### Added

- **The catalogue now records each dataset's service type, and two in five are a
  dead end.** 4,770 of 11,932 OpenAPI datasets are `LINK`: the portal publishes no
  spec for them and only links to the publisher's site, so `describe` cannot
  produce an endpoint and an application spent on one buys a key that cannot be
  used here. Nothing surfaced that before — searching 폭염 returned a LINK dataset
  second, ahead of three callable ones, purely on application count.

  `catalog search --rest-only` (MCP `restOnly: true`) keeps only what the portal
  reports as REST; every result carries its `svcType` either way, and `catalog
  info` reports the breakdown. Verified against `describe` from the opposite
  direction: the LINK-labelled dataset reports `apiType: LINK` with zero
  operations, the REST-labelled one reports two operations with a live endpoint.

  Labels come from the portal's own `svcType` filter, and the counts it returns
  (REST 7,156 / LINK 4,770) account for the catalogue exactly. `sync` still starts
  with an unfiltered sweep that defines the catalogue, then labels what it found,
  so a service type nobody here has heard of yet leaves an entry **unlabelled
  rather than missing or mislabelled** — the 6 datasets the portal reports as
  neither show up as 미확인. Sync now takes ~235s instead of ~160s.

## [0.2.0]

### Added

- **API catalogue** (`catalog sync|search|orgs|info`, MCP `catalog_search`) — the
  portal only answers keyword queries, so finding out whether a dataset exists
  meant inventing search terms one at a time and never knowing whether a miss
  meant "doesn't exist" or "wrong word". `sync` sweeps the whole OpenAPI list
  (11,932 datasets in ~160s, 60 requests) into a local snapshot; `search` answers
  from disk instantly, ranked by application count, because demand is the best
  available proxy for "this one is actually usable".

  The gap this closes is real and was measured, not assumed: while researching
  heatwave data, four separate keyword searches missed
  기상청_생활기상지수 (5,045 applications, carries the heat-index figures) because
  none of the guessed words matched its wording. One catalogue search finds it.

  Descriptions are stored but never returned — they are what makes matching work
  and also what wrecks an agent's context (ten of them is ~3,000 characters of
  prose nobody asked for). Results are compact rows plus the total match count, so
  a caller can tell it should narrow the query rather than page blindly.
- **Queries can be written as sentences.** `"폭염에 취약한 고령자 데이터"` used to
  return nothing, because every term had to appear and particles and the word
  데이터 never do. Terms are now reduced (trailing particles trimmed, fillers
  dropped) before matching. Entries matching *every* term still win; only when
  there are none are the terms ORed — and that widening is reported as
  `relaxed`/`matched` rather than hidden, because a widened search answers a
  different question than the one asked. A term in the dataset's name outranks the
  same term buried in its blurb.
- **`catalog sync --if-stale`** — syncs only when the snapshot is old, so a cron
  entry or CI step can refresh unconditionally without anyone having to remember
  the cadence.
- **`doctor` now checks catalogue freshness**, reporting a stale snapshot as
  drift. A stale catalogue keeps answering while silently omitting everything
  published since the sync, which is exactly the kind of quiet wrongness `doctor`
  exists to make loud.

### Fixed

- **`apply` no longer burns the login session.** The portal rotates its session
  cookie during the application flow, and the rotated cookie lived only inside the
  headless browser — so every `apply` left the saved session dead and the next
  command demanded a fresh login. The rotated session is now captured before the
  browser closes (and only if it actually works, so a failed apply cannot
  overwrite a good session with a broken one).
- **`login` no longer opens a second login screen.** Polling for completion
  navigated a fresh tab to an authenticated page each time, which the portal
  bounced back to its login wall — so the user watched a second login appear on
  top of the one they were using. Login is now detected by reading cookies without
  navigating at all.
- **A rejected serviceKey is retried once with a freshly read key.** The cached
  key is normally right, but goes stale when the key is reissued on the portal;
  previously that surfaced as an authentication failure the user had to diagnose.
- Gateway propagation guidance now states the measured wait (7~10 minutes; the
  portal's own ceiling is an hour) and says explicitly that `list_applications`
  showing 승인 does not yet mean callable.
- `catalog sync` progress reported every 1,000 datasets, which left the first
  stretch of a multi-minute command silent and indistinguishable from a hang; it
  now reports every page.

## [0.1.1]

### Fixed

- **`logout` now removes the Chrome profiles**, not only the stored cookies and
  cached serviceKey. The login profile accumulates the cookies of whatever the
  human logged in *with* — an SSO provider's session, some of them persistent —
  and the headless profile holds the session gongctl injected. Leaving those
  behind after an explicit logout was the wrong boundary. Verified: 4.2 GB → 0 B,
  no cookie database left under the config directory.
- README's security section now states what is actually written to disk (with
  permissions), what `logout` removes, and the risks that remain: the files are
  `0600` but not encrypted; the local CDP port is reachable by other processes on
  the same machine while `login`/`apply` runs; MCP `apply` creates real
  applications without a human confirmation, so prompt injection through portal
  text can produce unwanted ones (the CLI's y/N confirm is the safer path); and
  the serviceKey is account-wide.

## [0.1.0]

First release. A Go CLI + MCP server that automates data.go.kr (공공데이터포털)
so an AI agent can go from "I need this data" to actual API responses without a
human touching the portal.

**A person logs in once in a browser. Everything after that — searching,
applying, confirming approval, fetching the issued key, calling the API — the
agent does itself.** No key is ever copied and pasted; after login no browser
window stays on screen.

Verified end to end on a real data.go.kr account: search → apply (auto-approved)
→ approval confirmed → serviceKey fetched → API called, with zero visible
browsers throughout.

### Added

- **Dataset search** (`search`, MCP `search_datasets`) — keyword search over
  data.go.kr's file and OpenAPI datasets. Results carry each dataset's publisher,
  last-modified date, view count and application count, so a dataset can be
  judged without opening its page. `--per-page` sweeps large result sets in few
  requests (the full OpenAPI catalogue — 11,932 datasets — in 60).
- **활용신청 automation** (`apply`, MCP `apply`) — fills and submits the
  application form by driving the portal's own `fn_save()`, so the portal builds
  and validates the payload. Auto-approved dev accounts get a key immediately.
- **Application list** (`applications`, MCP `list_applications`) — status, account
  type, and expiry. Paginated, so accounts with more than ten applications are
  reported in full.
- **serviceKey retrieval** (`key`, MCP `get_api_key`) — reads the account key the
  portal issues on first approval. `call` uses it automatically when `--key` is
  omitted, which is what closes the loop for an agent.
- **OpenAPI describe** (`describe`, MCP `describe_api`) — surfaces operations,
  endpoints and request variables. Reads the Swagger 2.0 document the portal
  embeds in the page when present (the authoritative source) and falls back to
  the rendered tables. Reports the portal's `API 유형`: REST pages carry a spec,
  LINK pages only point at the publisher's site. Surface-only — it never invents
  a parameter, and says where the spec actually lives when the page has none.
- **Authenticated call** (`call`, MCP `call_api`) — injects the serviceKey,
  converts XML responses to JSON, and surfaces error codes rather than swallowing
  them. A 403 right after approval is explained as gateway propagation (minutes,
  not a key problem) instead of being left to guesswork.
- **`doctor`** — drives each scraping seam live and reports ok/drift/skipped,
  exiting non-zero on drift. This project scrapes fragile HTML by necessity, so
  drift is made loud rather than absorbed.
- **MCP server** (`mcp`) — six tools plus a `gongctl://guide` resource, over
  stdio.
- Output as `json` / `jsonl` / `table`; goreleaser + Homebrew tap +
  `install.sh` / `install.ps1` distribution.

### Security

- The login browser is closed once its session cookies have been copied out, so
  no window and no browser process is left running. Reads then go over plain
  HTTP; only 활용신청 submission needs a browser, and that one runs **headless**
  with the session injected.
- Chrome is launched **without** `--remote-allow-origins=*`, so a malicious local
  web page cannot open the CDP port and drive the authenticated session (Chrome
  rejects foreign-Origin WebSocket upgrades; verified by spike). chromedp still
  attaches, as it sends no Origin header.
- The serviceKey is never logged or persisted in the clear: it is redacted from
  transport-error messages, and the cached copy is written `0600`. `logout`
  clears both the cookies and the cached key.

### Known limitations

- Only auto-approved applications work; 심의(manual-review) datasets are listed
  with their status but not driven to approval.
- A freshly approved API answers 403 at the gateway for minutes (about 8 in
  testing, up to an hour by the portal's own guidance) before it can be called.
- LINK-type datasets have no spec on the portal, so `describe` can only say so
  and point at the publisher.
- The portal's HTML can change at any time; `doctor` exists to detect that.
