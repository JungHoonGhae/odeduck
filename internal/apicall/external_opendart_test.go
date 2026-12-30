package apicall_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/odeduck/internal/apicall"
	"github.com/JungHoonGhae/odeduck/internal/catalog"
	"github.com/JungHoonGhae/odeduck/internal/fetch"
	"github.com/JungHoonGhae/odeduck/internal/mcpserver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// 아래 회사와 공시는 모두 합성 자료다. 실제 OpenDART 응답은 인증키가 없어 확인하지 못했다.
const dartListPK = "3075133"

var dartKey = strings.Repeat("0a1b", 10)

type dartCredentials struct{}

func (dartCredentials) DataGoKR(context.Context) (string, error) {
	return "", fmt.Errorf("DART 호출이 data.go.kr 인증키를 읽었습니다")
}
func (dartCredentials) InvalidateDataGoKR() {}
func (dartCredentials) External(_ context.Context, provider, scope string) (string, string, error) {
	if provider != "opendart" || scope != "https://opendart.fss.or.kr/api/" {
		return "", "", fmt.Errorf("잘못된 credential scope %s %s", provider, scope)
	}
	return dartKey, "", nil
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func corpCodeZip(t *testing.T) string {
	t.Helper()
	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	file, err := archive.Create("CORPCODE.xml")
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprint(file, `<?xml version="1.0" encoding="UTF-8"?><result>
<list><corp_code>00000001</corp_code><corp_name>한빛가상전자</corp_name><stock_code>999991</stock_code><modify_date>20260101</modify_date></list>
<list><corp_code>00000002</corp_code><corp_name>(주)한빛가상전자</corp_name><stock_code> </stock_code><modify_date>20250101</modify_date></list>
<list><corp_code>00000003</corp_code><corp_name>한빛가상전자부품</corp_name><stock_code> </stock_code><modify_date>20240101</modify_date></list>
<list><corp_code>00000005</corp_code><corp_name>노출가상회사`+dartKey+`</corp_name><stock_code> </stock_code><modify_date>20240101</modify_date></list>
<list><corp_code>00000004</corp_code><corp_name>푸른가상물산</corp_name><stock_code> </stock_code><modify_date>20240101</modify_date></list>
</result>`)
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func dartSession(t *testing.T) *mcp.ClientSession {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	if err := (&catalog.Catalog{SyncedAt: time.Now(), Type: "ALL", Source: catalog.SourceWeb, Entries: []catalog.Entry{
		{PK: dartListPK, Title: "금융감독원_공시정보_공시검색", Org: "금융감독원", SvcType: catalog.SvcLINK},
	}}).Save(); err != nil {
		t.Fatal(err)
	}
	portal := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/data/" + dartListPK + "/openapi.do":
			fmt.Fprint(w, `<html><body><h1 class="h-tit">공시검색</h1><ul><li><strong class="key">API 유형</strong><div class="value">LINK</div></li></ul></body></html>`)
		case "/tcs/dss/selectApiLinkUrl.do":
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"linkUrl":"http://opendart.fss.or.kr/guide/detail.do?apiGrpCd=DS001&apiId=2019001","status":true}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(portal.Close)
	archive := corpCodeZip(t)
	provider := roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Scheme != "https" || r.URL.Host != "opendart.fss.or.kr" || r.URL.Query().Get("crtfc_key") != dartKey {
			t.Errorf("검증되지 않은 요청: %s %s", r.URL.Host, r.URL.Path)
		}
		status, contentType, body := 200, "application/json;charset=UTF-8", ""
		switch q := r.URL.Query(); {
		case r.URL.Path == "/api/corpCode.xml":
			if q.Has("corp_name") {
				t.Error("로컬 조건 corp_name이 제공기관으로 나갔습니다")
			}
			contentType, body = "application/x-msdownload", archive
		case r.URL.Path == "/api/company.json":
			body = fmt.Sprintf(`{"status":"000","message":"정상","corp_code":%q,"corp_name":"한빛가상전자","bizr_no":"000%s","adres":"가상시 %s로"}`, q.Get("corp_code"), q.Get("corp_code")[1:], q.Get("corp_code"))
		case q.Get("corp_code") == "00000001":
			body = `{"status":"000","message":"정상","page_no":1,"page_count":10,"total_count":2,"total_page":1,"list":[
				{"corp_code":"00000001","corp_name":"한빛가상전자","stock_code":"999991","report_nm":"[기재정정]사업보고서 (2025.12)","rcept_no":"20260401000002","rcept_dt":"20260401","rm":""},
				{"corp_code":"00000001","corp_name":"한빛가상전자","stock_code":"999991","report_nm":"사업보고서 (2025.12)","rcept_no":"20260331000001","rcept_dt":"20260331","rm":"정"}]}`
		case q.Get("corp_code") == "00000002":
			body = `{"status":"013","message":"조회된 데이타가 없습니다."}`
		case q.Get("corp_code") == "00000003":
			body = `{"status":"020","message":"요청 제한을 초과하였습니다."}`
		default:
			status, body = 500, `{}`
		}
		return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {contentType}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})
	client := fetch.New(fetch.WithDelay(0))
	server := mcpserver.New(mcpserver.Deps{Fetch: client, BaseURL: portal.URL,
		Caller: apicall.NewDatasetCallerWithTransport(client, portal.URL, dartCredentials{}, provider)})
	clientSide, serverSide := mcp.NewInMemoryTransports()
	if _, err := server.Connect(context.Background(), serverSide, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).Connect(context.Background(), clientSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}

func callTool(t *testing.T, session *mcp.ClientSession, name string, args map[string]any) (map[string]any, string, bool) {
	t.Helper()
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(res)
	if strings.Contains(string(raw), dartKey) {
		t.Fatalf("%s 결과에 인증키가 있습니다", name)
	}
	structured, _ := json.Marshal(res.StructuredContent)
	var out map[string]any
	_ = json.Unmarshal(structured, &out)
	return out, string(raw), res.IsError
}

func callDART(t *testing.T, session *mcp.ClientSession, op string, params map[string]any) (map[string]any, string, bool) {
	t.Helper()
	return callTool(t, session, "call_api", map[string]any{"pk": dartListPK, "op": op, "params": params})
}

func TestOpenDARTReachesFilingOriginalsThroughExistingTools(t *testing.T) {
	session := dartSession(t)
	tools, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(tools.Tools) != 10 {
		t.Fatalf("도구 수 = %d, 새 자료원은 도구를 늘리지 않아야 합니다", len(tools.Tools))
	}
	found, raw, failed := callTool(t, session, "catalog_search", map[string]any{"query": "공시검색", "semantic": false})
	if failed || len(found["hits"].([]any)) != 1 {
		t.Fatalf("찾기: %s", raw)
	}
	_, raw, failed = callTool(t, session, "inspect_dataset", map[string]any{"pk": dartListPK})
	if failed || !strings.Contains(raw, "findCompany") || !strings.Contains(raw, "crtfc_key") {
		t.Fatalf("살펴보기: %s", raw)
	}

	companies, raw, failed := callDART(t, session, "findCompany", map[string]any{"corp_name": "주식회사 한빛가상전자"})
	if failed {
		t.Fatal(raw)
	}
	body := companies["body"].(map[string]any)
	if body["sameName"] != 2.0 || body["matched"] != 3.0 || body["scannedCompanies"] != 5.0 {
		t.Fatalf("후보 수: %s", raw)
	}
	last := body["candidates"].([]any)[2].(map[string]any)
	if last["corp_code"] != "00000003" || last["nameMatch"] != "contains_name" {
		t.Fatalf("이름만 비슷한 회사를 구분하지 못했습니다: %s", raw)
	}
	numbers := map[string]bool{}
	for _, code := range []string{"00000001", "00000002"} {
		profile, raw, failed := callDART(t, session, "company", map[string]any{"corp_code": code})
		if failed {
			t.Fatal(raw)
		}
		numbers[profile["body"].(map[string]any)["bizr_no"].(string)] = true
	}
	if len(numbers) != 2 {
		t.Fatal("같은 이름의 두 회사가 사업자등록번호로 갈리지 않습니다")
	}

	list, raw, failed := callDART(t, session, "list", map[string]any{"corp_code": "00000001", "bgn_de": "20260101", "end_de": "20261230"})
	if failed {
		t.Fatal(raw)
	}
	links := list["sourceLinks"].(map[string]any)
	if links["20260401000002"] != "https://dart.fss.or.kr/dsaf001/main.do?rcpNo=20260401000002" || len(links) != 2 {
		t.Fatalf("원문 링크: %v", links)
	}
	if _, err := time.Parse(time.RFC3339, fmt.Sprint(list["retrievedAt"])); err != nil || !strings.HasSuffix(fmt.Sprint(list["sourceUrl"]), "/data/"+dartListPK+"/openapi.do") {
		t.Fatalf("출처·수집 시각: %v %v", list["sourceUrl"], list["retrievedAt"])
	}
	if list["noData"] != nil || !strings.Contains(raw, "기재정정") {
		t.Fatalf("정상 목록 표시: %s", raw)
	}
}

func TestOpenDARTSeparatesNoDataFromFailure(t *testing.T) {
	session := dartSession(t)
	period := func(code string) map[string]any {
		return map[string]any{"corp_code": code, "bgn_de": "20260101", "end_de": "20261230"}
	}
	for _, tt := range []struct {
		name, op string
		params   map[string]any
		noData   bool
	}{
		{"공시 없음", "list", period("00000002"), true},
		{"회사 없음", "findCompany", map[string]any{"corp_name": "없는가상회사"}, true},
		{"요청 제한", "list", period("00000003"), false},
		{"서버 오류", "list", period("00000009"), false},
		{"회사 조건 없는 목록", "list", map[string]any{"bgn_de": "20260101", "end_de": "20261230"}, false},
		{"법인격만 있는 이름", "findCompany", map[string]any{"corp_name": "주식회사"}, false},
		{"압축 안에 든 인증키", "findCompany", map[string]any{"corp_name": "노출가상회사"}, false},
		{"직접 넣은 인증키", "list", map[string]any{"corp_code": "00000001", "bgn_de": "20260101", "end_de": "20261230", "crtfc_key": "x"}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			out, raw, failed := callDART(t, session, tt.op, tt.params)
			if failed == tt.noData || (out["noData"] == true) != tt.noData {
				t.Fatalf("noData=%v 오류=%v, want noData=%v: %s", out["noData"], failed, tt.noData, raw)
			}
		})
	}
}

// goal도 call_api처럼 「자료 없음」과 실패를 구분하고 원문 주소를 남겨야 한다.
func TestOpenDARTGoalKeepsNoDataAndFilingLinks(t *testing.T) {
	session := dartSession(t)
	started, raw, failed := callTool(t, session, "goal", map[string]any{"goal": "가상 회사의 공시 기록을 찾아 줘", "requireSemantic": false})
	if failed {
		t.Fatal(raw)
	}
	state := started["state"].(map[string]any)
	act := func(decision map[string]any) string {
		out, raw, failed := callTool(t, session, "goal", map[string]any{"sessionId": started["sessionId"], "revision": state["revision"], "fullState": true, "decision": decision})
		if failed {
			t.Fatal(raw)
		}
		state = out["state"].(map[string]any)
		return raw
	}
	act(map[string]any{"action": "define", "contract": map[string]any{
		"outcome": "회사 공시 목록", "region": "전국", "period": "2026년", "coverage": "sample",
		"roles":   []any{map[string]any{"id": "filing", "description": "공시 기록"}},
		"outputs": []any{map[string]any{"id": "report", "role": "filing", "type": "string", "description": "보고서명"}}}})
	act(map[string]any{"action": "search", "query": "공시검색", "role": "filing", "reason": "공시 목록"})
	act(map[string]any{"action": "inspect", "pk": dartListPK})
	page := "/data/" + dartListPK + "/openapi.do"
	list := func(code string) (map[string]any, string) {
		raw := act(map[string]any{"action": "sample", "sample": map[string]any{"pk": dartListPK, "delivery": "api", "operation": "list",
			"params": map[string]any{"corp_code": code, "bgn_de": "20260101", "end_de": "20261230"}, "rowPath": "/list"}})
		attempts := state["sampleAttempts"].([]any)
		return attempts[len(attempts)-1].(map[string]any), raw
	}
	gaps := func() int { g, _ := state["gaps"].([]any); return len(g) }

	out, raw, failed := callTool(t, session, "goal", map[string]any{"sessionId": started["sessionId"], "revision": state["revision"], "fullState": true,
		"decision": map[string]any{"action": "sample", "sample": map[string]any{"pk": dartListPK, "delivery": "api", "operation": "list",
			"params": map[string]any{"corp_code": "00000001", "crtfc_key": "typed-by-the-model"}}}})
	if strings.Contains(raw, "typed-by-the-model") {
		t.Fatalf("직접 넣은 인증키가 goal 기록에 남았습니다: %s", raw)
	}
	if !failed {
		state = out["state"].(map[string]any)
		if attempts, _ := state["sampleAttempts"].([]any); len(attempts) != 0 {
			t.Fatalf("인증키가 든 요청이 시도로 기록됐습니다: %v", attempts)
		}
	}

	before := gaps()
	if attempt, raw := list("00000002"); attempt["status"] != "no_data" || attempt["failureKind"] != nil || !strings.HasSuffix(fmt.Sprint(attempt["sourceUrl"]), page) || gaps() != before {
		t.Fatalf("자료 없음이 실패로 남았습니다: %v\n%s", attempt, raw)
	}
	if attempt, raw := list("00000003"); attempt["status"] != "failed" || gaps() != before+1 {
		t.Fatalf("요청 제한이 실패로 남지 않았습니다: %v\n%s", attempt, raw)
	}
	attempt, raw := list("00000001")
	if attempt["status"] != "acquired" {
		t.Fatalf("공시 목록: %v\n%s", attempt, raw)
	}
	seen := state["observations"].([]any)[0].(map[string]any)
	links, _ := seen["sourceLinks"].(map[string]any)
	if links["20260401000002"] != "https://dart.fss.or.kr/dsaf001/main.do?rcpNo=20260401000002" || !strings.HasSuffix(fmt.Sprint(seen["sourceUrl"]), page) {
		t.Fatalf("원문 주소가 없습니다: %v", seen)
	}
}
