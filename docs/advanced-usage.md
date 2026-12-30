# 상세 사용법

처음 설치하고 AI에 연결하려면 [README의 빠른 시작](../README.md#빠른-시작)을 따른다.
이 문서는 명령을 직접 실행하거나 검색·분석 설정을 조정할 때 참고한다.

[직접 신청·조회](#활용신청과-첫-호출) · [질문으로 탐색](#cli에서-목표로-탐색하기) ·
[목표 실행](#목표에서-결과까지-실행하기--experimental) · [Agent Skill](agent-skills.md) · [로그인·데이터 취급](#인증과-데이터-취급)

## 활용신청과 첫 호출

MCP에서는 에이전트가 검사 결과에 따라 `apply`와 `call_api`를 이어 간다. 직접 실행하려면 아래 CLI 명령을 사용한다.
고른 데이터의 `PK`는 검색 결과에서 확인한다.

```sh
odeduck inspect <PK> --observe

# 활용신청·인증 호출이 필요할 때 data.go.kr에 한 번 로그인한다.
odeduck login

# 신청이 필요한 API만 실행한다. CLI는 제출 전 y/N을 묻는다.
odeduck apply <PK> --purpose "공공데이터 비교 분석" --category research

# 검사 결과에 맞는 operation과 필수 파라미터를 사용한다.
odeduck call --pk <PK> --op <OPERATION> --param <NAME>=<VALUE>
```

`call`은 인증키를 내부에서 넣는다. 자동승인 후 게이트웨이 반영이 늦으면 `--wait 10m`으로
새 키 발급이나 재신청 없이 기다릴 수 있다.

| 제공형 | 취득 방식 |
| --- | --- |
| `REST` | 포털의 공식 operation·필수 파라미터·승인 상태를 확인해 호출 |
| `LINK` | SafetyKorea·FoodSafetyKorea·VWorld 등 검증된 adapter로 호출. 미지원 기관은 공식 경로 안내 |
| `FILE` | 지원되는 다운로드 자산에서 CSV·SHP의 DBF·XLSX 컬럼과 제한된 표본을 관찰 |

## CLI에서 목표로 탐색하기

검색어를 직접 정하기 어려우면 `catalog discover`에 질문을 전달한다. 설치·로그인된
Codex·Claude·Gemini·Cursor 중 하나가 검색 계획을 만든다.

```sh
odeduck catalog discover \
  "장마철에도 매출이 덜 흔들릴 동네 카페 후보를 찾고 싶어. 어떤 데이터를 같이 봐야 하는지 찾아줘." \
  --connections --limit 12 --semantic=false -f table
```

<details>
<summary>실제 검색 예시: 강수·유동인구·침수 기록을 함께 찾은 결과</summary>

아래는 실제 실행에서 찾은 연결 후보다. 강수 비교군·유동인구·침수 기록을 함께 제시했고
예상 결합키와 검증 전 한계를 남겼다. 매출 안정성이나 실제 데이터 결합을 입증한 결과는 아니다.

<p align="center">
  <img src="assets/odeduck-linkedin-demo.svg" width="900" alt="실제 catalog discover 실행에서 강수 비교군, 시간대별 유동인구, 침수 기록을 서로 다른 연결 후보로 찾고 각 데이터의 PK와 예상 결합키, 검증 전 한계를 표시한 결과">
</p>
<p align="center">
  <sub>v0.16.0 · 2026-09-03 · <code>catalog discover --connections</code> · data.go.kr 로그인·API 키·Ollama 없이 실행 · <a href="research/launch-readiness-linkedin-geeknews-2026-09.md">실행 조건과 후보 PK</a></sub>
</p>

</details>

`--semantic=false`는 Ollama 없이 실행하는 검색이다. 의미 검색을 함께 쓰려면 로컬 Ollama를
실행한 상태에서 `odeduck catalog semantic-build`로 인덱스를 만든다. 이후 `--semantic=false`를 빼면 된다.
의미 검색이 반드시 필요한 조사에는 `--require-semantic`을 사용한다. 인덱스나 Ollama에 문제가 있으면
일반 검색으로 조용히 대체하지 않고 실패한다.

<a id="목표에서-결과까지-실행하기--experimental"></a>

## 목표에서 결과와 근거까지: goal

CLI와 MCP 모두 `goal`을 사용합니다. 사용자가 목표를 말하면 필요한 자료와 연결 자료를 발견하고,
검사·취득·계산·검토 결과에 따라 대안을 찾습니다. 검색 목록이나 한 행의 생성만으로 완료하지 않습니다.
현재 지원 범위는 설치된 `odeduck goal --help` 또는 MCP의 `odeduck://guide`에서 확인합니다.

### 실행 준비와 명령

MCP에서는 현재 연결된 AI가 계획과 결과 해석을 맡습니다. 별도 Codex·Claude·Gemini CLI를
설치하거나 또 다른 모델을 실행할 필요가 없습니다. 로컬 의미 검색은 목표 실행 전에 준비합니다.

```sh
odeduck catalog semantic-build
odeduck mcp
```

선택한 원문 셀을 host가 더 읽어야 한다면 서버 시작 시 `--share-goal-evidence`를 사용합니다.
이 설정만으로 별도 모델을 호출하지는 않습니다. 기본 계산 결과 반환과 선택 원문 공개는 구분합니다.

단독 CLI에는 대화 중인 host가 없으므로 설치·로그인된 계획 모델이 필요합니다.

```sh
odeduck goal "사람들이 잘 모르는 흥미로운 사실을 발견하고, 원문과 출처를 확인해주세요" --agent codex
```

별도 검토가 없으면 계산 결과와 `review_required`를 반환하고 추가 계획 호출을 멈춥니다.
종료 코드는 목표 전체가 독립 검토를 마치지 않았음을 나타냅니다. 호출자는 artifact와 남은 조건을
검토해야 하며, 실패 코드만 보고 실제 산출물이 없다고 판단하면 안 됩니다.

추가 모델 검토를 원할 때만 고정 수신자를 명시합니다. 선택 원천 값도 해당 수신자에게 전달됩니다.

```sh
odeduck goal "목표" --review-with codex
# MCP에서도 추가 검토가 필요한 경우에만 사용합니다.
odeduck mcp --review-with codex
```

`--review-with`는 원천 보고, 지원하는 관계·계산, 원천에 근거한 요청 범위의 검토를 함께 허용합니다.
선택 근거는 최대 8개/64 KiB이며 검토 입력은 최대 96 KiB입니다. 별도 검토는 최대 세 번입니다.
인증키는 전송하지 않으며, 공간·인과·사업 판단이나 현장 검증을 자동 승인하지 않습니다.
MCP tool의 인자로 이 권한을 켤 수 없고, 기존 `call_api`·실행 결과 반환과는 별도 정책입니다.

이전 대화의 예시나 조건을 참조한다면 MCP 시작 요청의 `context`, CLI의 선택형 `--context`에 필요한
맥락만 전달합니다. 최대 8000 UTF-8 bytes이며 인증정보를 넣지 않습니다. 계획과 별도 검토에 같은
맥락이 전달되지만 원천 근거·결과 승인·권한으로 취급하지 않습니다. 시작 후 변경할 수 없습니다.

### 실행과 복구

- 실행 전 카탈로그·의미 검색을 점검합니다. 실제 실행 파일·빌드·지침 해시와 허용 행동은 `runtime`에 표시합니다.
- 의미 검색이 중간에 막히면 오류 원인을 복구한 뒤 MCP의 같은 `goal` 세션에서 `retry_search`를 사용합니다. 검색어·역할·목표·만료·실패 기록·예산은 유지합니다. 동일 검색은 최초 포함 최대 세 번입니다.
- API 접근권한이 없으면 신청 목록으로 로그인과 승인을 확인합니다. 로그인이 필요하면 사람이 처리하며, 허용된 활용신청 후 같은 목표의 `retry_sample`로 이어갑니다. 독립 CLI 실행기는 아직 신청을 직접 제출하지 않습니다.
- 기본 실행 한도는 32단계입니다. 모델 CLI의 이용 비용·호출 한도가 적용됩니다.
- JSON의 `artifact`, `evaluation`, `gaps`에서 결과·근거·미충족 조건을 확인합니다. 미완료는 실패 종료 코드로 반환합니다.

`sample_executed`는 제한된 데이터로 계산이 실행됐다는 뜻입니다. 필수 역할·범위·출력과 별도 검토가
충족돼야 `output_ready`가 됩니다. 일반적인 모든 목표의 자율 완주는 계속 개발·검증 중입니다.
[검토 범위](specs/goal-source-report-review-v1.md)와 [제품 의도](../INTENT.md)는 유지합니다.

기존 `solve` 명령과 세분화된 검토 플래그는 호환용으로 남습니다. 새 사용은 `goal`을 사용하고,
별도 검토가 필요할 때만 `--review-with`를 추가합니다. MCP의 이전 `advance_goal` 호출자는 새 서버에 다시 연결해 `goal` 스키마를 사용해야 합니다.

### 반복 입력과 사용량

기본 지침은 짧게 전달하고 `read_guide`로 필요한 상세 topic을 읽습니다. MCP는 처음에 전체 snapshot,
이후에는 `baseRevision` 기준 RFC 6902 `changes`를 반환합니다. 변경을 이전 state에 적용하며,
맥락을 잃으면 `sessionId`와 `fullState:true`로 전체 상태를 다시 읽습니다. 기존 클라이언트도
`fullState:true`로 전체 응답을 유지할 수 있습니다. 한도·출처·검토 판정은 동일합니다.

JSON의 `modelUsage`는 오데덕이 **추가로 실행한 모델**의 호출별 입력·출력·캐시 토큰과 전송 바이트를
기록합니다. 현재 Codex·Claude의 보고 형식을 인식하며, 미지원 형식은 `unreportedCalls`에 표시합니다.
캐시 토큰은 입력 토큰에 포함된 부분이며 다시 더하지 않습니다. 바이트 수는 토큰·과금액이 아닙니다.
MCP host의 모델 사용량과 로컬 임베딩은 포함되지 않으므로 호출 0을 전체 AI 비용 0으로 해석하면 안 됩니다.

<details>
<summary>지원 연산과 원천 추적 범위</summary>

실제 결합은 API·직접 CSV·ZIP 내부 CSV·XLSX 셀 범위·포털 STD의 제한된 표본을 지원한다. 먼저 필수 역할·범위·출력을 고정하고,
빠진 항목이 있으면 부분 결과로 남겨 탐색을 계속한다. 한 원천의 필드 조회·집계도 가능하며 결합은 선택 연산이다.
`sample_executed`는 표본 실행 결과이며, 필수 요구 충족이나 의미 검증과는 별개다.

출처, 요청 조건, 원본 위치와 연결하지 못한 기록을 추적한다. 원천에 적힌 값, 계산 결과, 해석과 가설은 구분한다.
직접 CSV는 선택적으로 전체를 순차 검사하고, 관측한 좌표를 기준으로 전체 일치 레코드의 최근접 후보를
계산할 수 있다. 이 구면 거리는 실제 이동 경로나 현재 접근 가능성을 뜻하지 않는다.
전체 CSV 검사에서는 `sample.whereIn`으로 여러 지역·연령처럼 정확한 값 목록을 함께 고를 수 있다.
파일 전체 검사와 일치 행의 실제 보관, 요청한 집단 전체의 확보는 각각 구분해 보고한다.

검사한 FILE의 등록된 공식 HTML 설명은 `sample`의 `delivery:"document"`로 별도 관측할 수 있다.
선택 공개한 원문만 `composition.support`로 해석 검토에 연결하며 계산 행이나 모집단 증거로 자동
승격하지 않는다. 현재 지원은 행안부 월간 통계 도움말과 등록된 KOSIS 공식 답변이며 임의 URL·PDF는
지원하지 않는다. [보조 문서 읽기 계약](specs/source-document-acquisition-v1.md)에 범위를 명시했다.
[실행 계약과 한계](specs/goal-driven-composition-v1.md)를 확인할 수 있다.

</details>

<details>
<summary>연결 판정을 장부에 남기는 조건</summary>

연결 판정은 MCP의 `record_connection_assessment`로 로컬 장부에 남길 수 있다. 출처·필드·관측 시점·
표본 집계를 보존하며 API 응답 원문이나 인증정보는 저장하지 않는다. `sample_verified`는 같은 MCP
세션의 최근 `call_api` profile 영수증과 일치해야 한다. `goal`은 장부에 자동 기록하지 않는다.
저장·판정 조건은 [연결 근거 장부 명세](specs/connection-evidence-ledger-v1.md)에 있다.

</details>

## 인증과 데이터 취급

`odeduck login`은 사람이 정부 SSO 로그인을 마치면 쿠키를 저장하고 브라우저를 닫는다.
정부 SSO나 제공기관의 심의승인을 우회하지 않는다. data.go.kr의 계정 키와 외부 provider 키는 구분하며
확인한 호출 범위에서만 사용한다. 인증키는 MCP 입력·출력이나 로그에 내보내지 않는다.

세션과 키는 운영체제의 사용자 설정 디렉터리에 파일 권한으로 보호해 저장하며 암호화되지는 않는다.
`odeduck logout`은 세션, data.go.kr 키, provider 키와 Chrome 프로파일을 지운다.

MCP의 `apply`는 확인 대화 없이 실제 활용신청을 만들 수 있다. 제출 전에 직접 확인하려면
`y/N`을 묻는 CLI를 사용한다. 포털 HTML 변경은 `odeduck doctor`와 실호출 점검으로 감시한다.

`catalog discover`와 `goal`은 자연어 목표를 선택한 AI 제공자에게 전달한다. `discover`는
해당 에이전트의 로그인 토큰을 읽거나 저장하지 않는다. Cursor는 격리된 초기 검색 계획에만 사용하며
실제 카탈로그 메타데이터를 보내지 않는다. 미공개 정보를 목표에 포함하기 전에 전송 범위를 확인해야 한다.

목표 실행기의 선택 근거 공개 설정과 일반 MCP 응답은 별개다. `call_api`의 원문 결과는 MCP host가
받는다. 원천 데이터의 이용조건과 전송 권한은 각 제공기관 정책을 따른다.
자세한 경계는 [ADR](adr/)과 [provider adapter guide](provider-adapters.md)에 있다.

## Go 소스 설치와 카탈로그 동기화

Go 1.26.12 이상:

```sh
go install github.com/JungHoonGhae/odeduck/cmd/odeduck@latest
odeduck catalog sync
```

릴리스 설치기는 checksum을 검증하고 같은 릴리스의 카탈로그 스냅샷을 설치한다.
소스 설치에는 이 prebuilt 카탈로그가 포함되지 않으므로 첫 검색 전에 한 번 동기화한다.
전체 동기화의 웹 보강은 수십 분 걸릴 수 있다. 빠른 월간 CSV 목록만 필요하면
`odeduck catalog sync --source official-file`을 사용한다. 이 빠른 목록에는 일부 API·FILE 복수
제공형이 빠질 수 있으므로, 완전한 제공형 탐색에는 릴리스 카탈로그를 권장한다.
