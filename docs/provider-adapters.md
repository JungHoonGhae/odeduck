# LINK provider adapter guide

`data.go.kr`의 LINK 데이터셋은 포털 바깥의 서로 다른 API 계약으로 연결된다.
odeduck은 provider마다 MCP tool을 추가하지 않고
`catalog_search → inspect_dataset → call_api` 세 진입점 안에서 provider별 차이를 격리한다.
`describe_api`는 기존 API-only 클라이언트를 위한 호환 도구다.

## 어디까지 템플릿화되는가

**provider 단위 adapter는 충분히 정형화할 수 있지만, 모든 사이트를 한 raw caller로 만들 수는 없다.**

바깥 기관 하나는 **기관 모듈**(provider module) 하나다. `internal/apicall/external_adapter_<기관>.go` 한 파일에
주소 알아보기, 요청 만들기, 답 풀이와 오류 해석, 인증키 자리와 범위, 점검용 주소가 모인다. 공통 호출기는
모든 기관에 똑같이 적용되는 안전 규칙만 맡는다.

```text
portal LINK URL
  → 기관 모듈: exact URL 확인과 근거가 있는 contract
  → 기관 모듈: operation·parameter 검사 후 scope 아래의 path·query·Accept 설명
  → 공통 호출기: scope·HTTPS 확인, 인증키 삽입, redirect 거부, 크기 제한, 인증키가 든 응답 거부
  → 기관 모듈: 답 풀이와 provider 오류 해석
  → 공통 호출기: 풀이한 결과와 오류에서 인증키 재확인
```

기관 모듈이 채우는 부분은 exact host/path/query, API family, operation, 필수값·enum, 인증 위치와 scope,
provider 성공/오류 코드다. FoodSafetyKorea처럼 서비스마다 filter가 달라지는 경우에만 공식 상세 페이지를
읽는 inspector를 추가한다. 이 분리는 새 사이트의 차이를 억지로 하나의 규칙에 맞추지 않으면서도
보안·테스트·MCP 표면을 재사용하게 한다.

복사해서 시작할 파일:

- [기관 모듈 template](templates/external_adapter.go.tmpl)
- [contract/fail-closed test template](templates/external_adapter_test.go.tmpl)

## 현재 참조 구현

| Adapter | Revision | 호출 범위 | 인증 | Live canary |
|---|---:|---|---|---:|
| `safetykorea` | 2 | 인증·국내리콜·국외리콜 GET 5종 | `AuthKey` header | 1 |
| `vworld` | 3 | 고정 data-code 2D, address, search, WMS/WFS typed family | `key`와 선택 `domain` query | 5 |
| `foodsafetykorea` | 2 | `svc_no`별 list + 공식 요청인자 표의 동적 filter | `keyId` path | 1 |
| `seoul-open-data` | 2 | 일반·실시간 지하철 계약 분류; 호출은 HTTPS 부재로 차단 | 서로 다른 `KEY` path scope | 4 |
| `opendart` | 1 | 회사 찾기(고유번호 ZIP을 받아 로컬에서 이름 대조), 기업개황, 공시목록 | `crtfc_key` query | 3 |

SafetyKorea, FoodSafetyKorea, OpenDART와 VWorld의 위 family는
`invocationState=implemented`다. 서울은 `blocked_insecure_transport`이고, VWorld의 일반 catalog
page와 등록하지 않은 provider는 `not_implemented` 또는 `inspection_required`로 멈춘다.

구현 근거는 [provider 조사](research/link-provider-adapters.md), 호출 안전성 판단은
[자동 호출 타당성 조사](research/link-provider-invocation-feasibility.md), 실제 전후 효과는
[LINK 품질 평가](research/link-search-quality-evaluation.md)에 있다.

## 기관 모듈과 공통 호출기

### 기관 모듈

[`externalProvider`](../internal/apicall/external_adapter.go) 값 하나가 기관 하나다.

| 항목 | 맡는 일 |
|---|---|
| `ExternalProviderAdapterInfo` | 고유 ID, revision, 표시 이름, doctor가 점검할 `publicDataPk`와 주소 |
| `auth` | 인증키 자리(header·query·path)와 이름, 보낼 수 있는 exact HTTPS scope. 호출기, 키 보관소, 직접 넣은 인증키 거부가 모두 이 선언 하나를 읽는다 |
| `contractFor` | 포털이 반환한 URL을 exact origin·path·query로 판정하고 contract를 반환한다. 네트워크를 쓰지 않는다 |
| `request` | operation과 ordinary parameter를 검사하고 scope 아래의 path·query·Accept만 설명한다. 호출을 막아 둔 기관은 비워 둔다 |
| `readAnswer` | provider 성공 표시를 확인하고 결과를 정리한다. 실패는 오류로 돌려준다 |

ID·revision·표시 이름과 `auth`는 registry가 contract에 붙인다. 그래서 같은 값을 두 곳에 적지 않는다.

### 공통 호출기

[`ExternalCaller`](../internal/apicall/external_call.go)는 raw URL이나 raw auth parameter를 받지 않는다.
[`DatasetCaller`](../internal/apicall/dataset_caller.go)는 REST와 LINK를 한 번만 `describe`한 뒤 이 호출기로
dispatch하므로 CLI와 MCP가 같은 경계를 사용한다. 아래 규칙은 호출기에만 있다.

- 인증키는 `auth`가 정한 자리에만, HTTPS scope 아래로만 보낸다. scope를 벗어나는 path는 보내기 전에 거부한다.
- redirect는 따라가지 않는다. 답과 문서는 32 MiB, 압축을 푼 답은 256 MiB까지만 읽는다.
- 원문·구조화 값·content type·모듈이 풀어낸 결과·오류에 인증키가 있으면 전체를 거부한다.
- 등록된 인증키 이름에 값이 붙어 있으면 query·path·header 구분 없이 `goal`과 연결 근거 장부에서 거부하고,
  호출 오류 문구에서는 값만 가린다. 이름은 `auth`에서 읽는다. 이름이 그냥 `key`인 값은 평범한 URL에도 있으므로
  그 기관의 주소·호출이거나 글이 기관 ID를 말할 때만 거부한다. 장부는 기관을 모르므로 LINK 자료에 모두 적용한다.

모듈은 인증키 값과 HTTP client를 받지 않는다. 키 형식은 `call.keyMatches(정규식)`로 맞는지만 묻고, 공식 문서는
`call.inspect`로 읽는다. 모듈 파일이 통신 package를 가져오거나 호출기를 만지면
[안전 규칙 테스트](../internal/apicall/external_provider_safety_test.go)가 실패한다.

provider key는 별도 namespace에 저장한다.

```bash
odeduck provider-key set safetykorea
odeduck provider-key set foodsafetykorea
odeduck provider-key set vworld --domain https://example.com/map
odeduck provider-key status
odeduck provider-key delete vworld
```

비밀값은 command argument나 MCP payload로 받지 않는다. config directory의 제한된 하위에
provider별 원자적 파일로 저장하고(Unix `0600`; Windows 현재 사용자+SYSTEM 전용 protected
DACL) exact credential scope에서만 읽는다. `logout`은 현재·호환 config root의 이 파일과
중단된 원자적 쓰기 조각까지 지운다.

## adapter 추가 절차

1. provider의 공식 문서만 사용해 application URL, credential 위치·이름·scope, 문서 버전,
   실제 HTTPS transport와 provider 오류 코드를 확인한다.
2. template을 `internal/apicall/external_adapter_<기관>.go`로 복사해 채운다. host suffix나 넓은 path prefix가
   아니라 확인한 exact shape만 허용한다. 호출을 아직 확인하지 않았으면 `request`와 `readAnswer`를 비우고
   `InvocationNotImplemented`로 먼저 등록한다. 공개 `contract.operations`와 요청 검사는 하나의
   `[]externalOperation`에서 parameter·required·enum·path를 함께 읽는다. SafetyKorea와 OpenDART가 참조 구현이다.
3. [`externalProviders`](../internal/apicall/external_adapter.go) 끝에 그 값을 한 번 더한다. 공통 코드에서 고칠
   곳은 여기뿐이다. `provider-key`의 기관 목록, 키 scope, doctor 점검, 직접 넣은 인증키 거부가 이 등록을 따른다.
4. 정상 URL과 same-host wrong path, apex/subdomain spoof, userinfo, fragment, non-default port,
   encoded path, unknown·empty·repeated query 거부 fixture를 추가한다.
5. 요청(주소·header·query·인증키 자리), 답 풀이, provider 오류를 합성 응답으로 고정한다. 기존 기관은
   [고정 테스트](../internal/apicall/external_provider_golden_test.go)가 맡는다. 의도한 변경일 때만
   `go test ./internal/apicall -run Golden -update-provider-golden`으로 갱신하고 차이를 읽는다.
6. MCP JSON round-trip, `go test ./...`, `odeduck doctor --adapters-only`와 고정 자연어 검색
   시나리오를 통과시킨다.

## 언제 inspector가 필요한가

다음 조건이면 matcher에 endpoint 추측을 넣지 말고 `request`에서 `call.inspect`로 공식 문서를 읽는다.

- 같은 provider에서도 service ID마다 filter나 추가 path parameter가 다르다.
- 문서 화면이 실제 요청변수 표의 유일한 공식 source다.
- URL alone으로 credential subtype이나 API family를 판정할 수 없다.

기관 모듈은 exact documentation origin과 service ID 일치를 검사한다. HTTPS, response size, redirect 정책과
보관은 공통 호출기가 맡는다. 검사에 성공한 schema만 adapter ID·revision·service ID·문서 URL별로 짧게
캐시하고, 오류는 캐시하지 않으며 개수와 TTL을 제한한다. 공식 schema를 읽지 못하면 호출하지 않는다.
FoodSafetyKorea가 이 형태의 참조 구현이다. JavaScript 실행이나 로그인된 browser가 필요한
provider는 일반 parser template의 범위를 벗어나므로 별도 ADR과 위협 모델이 필요하다.

## 버전과 유지보수

세 숫자는 의미가 다르다.

- odeduck SemVer: 공개 CLI/MCP 호환성과 릴리즈 버전
- `adapterRevision`: matcher, family, auth scope, operation 계약이 바뀔 때 올리는 정수
- `documentationVersion`: provider가 게시한 문서 버전(없으면 비워 둠)

`verifiedAt`은 공식 근거를 마지막으로 재확인한 날짜다. 180일이 지나거나 live canary의 portal
URL·adapter 해석이 달라지면 doctor가 exit 1을 반환한다.

```bash
odeduck doctor --adapters-only -f table
```

매주 [LINK adapter drift workflow](../.github/workflows/adapter-drift.yml)가 같은 검사를 실행한다.
실패하면 canonical GitHub issue를 열거나 기존 이슈에 결과를 추가한다. URL fixture만 바뀌고 계약은
동일하면 revision을 유지할 수 있지만 matcher·auth·scope·family·operation이 바뀌면 revision을
올리고 공식 근거와 fixture를 함께 갱신한다.

## 저장소 경계

현재 adapter들은 하나의 Go 바이너리, 계약 타입, credential subsystem, 테스트와 릴리즈 주기를
공유하므로 단일 module이 더 단순하다. 독립 배포, 다른 runtime, 외부에서 import하는 안정 SDK가
필요해질 때 `packages/adapter-sdk`와 `adapters/*`로 분리하는 것이 monorepo 전환 시점이다. provider별
revision은 이미 독립적으로 추적하되 바이너리 SemVer는 하나로 유지한다.
