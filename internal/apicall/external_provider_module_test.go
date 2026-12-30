package apicall_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/odeduck/internal/apicall"
	"github.com/JungHoonGhae/odeduck/internal/catalog"
	"github.com/JungHoonGhae/odeduck/internal/doctor"
	"github.com/JungHoonGhae/odeduck/internal/fetch"
	"github.com/JungHoonGhae/odeduck/internal/mcpserver"
	"github.com/JungHoonGhae/odeduck/internal/providerauth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const fixtureAgencyKey = "FIXTURE-AGENCY-PASS"

// 새 기관은 파일 하나와 등록 한 곳으로 살펴보기, 키 보관, 호출, 기록 거부, 점검까지 이어진다.
func TestNewProviderNeedsOneModuleAndOneRegistration(t *testing.T) {
	const pk, secret = "99999999", fixtureAgencyKey
	const scope = "https://api.agency.example/v1/"
	portal := linkPortal(t, map[string]string{pk: "https://www.agency.example/guide"})
	if err := (&catalog.Catalog{SyncedAt: time.Now(), Type: "ALL", Source: catalog.SourceWeb, Entries: []catalog.Entry{
		{PK: pk, Title: "가짜 기관_목록", Org: "가짜 기관", SvcType: catalog.SvcLINK},
	}}).Save(); err != nil {
		t.Fatal(err)
	}
	client := fetch.New(fetch.WithDelay(0))
	session := func() *mcp.ClientSession {
		transport := roundTrip(func(r *http.Request) (*http.Response, error) {
			body := `{"ok":true,"items":[{"name":"가"}]}`
			switch got := r.URL.String(); got {
			case scope + "items.json?agency_pass=" + secret + "&name=%EA%B0%80":
			case scope + "items.json?agency_pass=" + secret + "&name=limited":
				body = `{"ok":false}`
			default:
				t.Errorf("요청 = %s", got)
			}
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
		})
		server := mcpserver.New(mcpserver.Deps{Fetch: client, BaseURL: portal.URL,
			Caller: apicall.NewDatasetCallerWithTransport(client, portal.URL, providerauth.Source{}, transport)})
		clientSide, serverSide := mcp.NewInMemoryTransports()
		if _, err := server.Connect(context.Background(), serverSide, nil); err != nil {
			t.Fatal(err)
		}
		connected, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).Connect(context.Background(), clientSide, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { connected.Close() })
		return connected
	}
	if err := providerauth.Set("fixture-agency", providerauth.Credential{Key: secret}); err == nil {
		t.Fatal("등록하지 않은 기관의 키가 저장됐습니다")
	}
	apicall.UseFixtureAgency(t)

	if ids := providerauth.ProviderIDs(); ids[len(ids)-1] != "fixture-agency" {
		t.Fatalf("키 이름 목록 = %v", ids)
	}
	if err := providerauth.Set("fixture-agency", providerauth.Credential{Key: secret}); err != nil {
		t.Fatal(err)
	}
	tools := session()
	if listed, err := tools.ListTools(context.Background(), nil); err != nil || len(listed.Tools) != 10 {
		t.Fatalf("새 기관은 도구를 늘리지 않아야 합니다: %v %v", listed, err)
	}
	page := "/data/" + pk + "/openapi.do"
	if _, raw, failed := callTool(t, tools, "inspect_dataset", map[string]any{"pk": pk}); failed || !strings.Contains(raw, "fixture-agency") || !strings.Contains(raw, scope) {
		t.Fatalf("살펴보기: %s", raw)
	}
	if out, raw, failed := callTool(t, tools, "call_api", map[string]any{"pk": pk, "params": map[string]any{"name": "가"}}); failed || fmt.Sprint(out["body"]) != "map[items:[map[name:가]] ok:true]" || !strings.HasSuffix(fmt.Sprint(out["sourceUrl"]), page) {
		t.Fatalf("호출: %s", raw)
	} else if _, err := time.Parse(time.RFC3339, fmt.Sprint(out["retrievedAt"])); err != nil {
		t.Fatalf("가져온 시각: %v", err)
	}

	started, raw, failed := callTool(t, tools, "goal", map[string]any{"goal": "가짜 기관 목록을 찾아 줘", "requireSemantic": false})
	if failed {
		t.Fatal(raw)
	}
	state := started["state"].(map[string]any)
	act := func(decision map[string]any) string {
		out, raw, _ := callTool(t, tools, "goal", map[string]any{"sessionId": started["sessionId"], "revision": state["revision"], "fullState": true, "decision": decision})
		if next, ok := out["state"].(map[string]any); ok {
			state = next
		}
		return raw
	}
	act(map[string]any{"action": "define", "contract": map[string]any{
		"outcome": "가짜 목록", "region": "전국", "period": "2026년", "coverage": "sample",
		"roles":   []any{map[string]any{"id": "item", "description": "가짜 목록"}},
		"outputs": []any{map[string]any{"id": "name", "role": "item", "type": "string", "description": "이름"}}}})
	act(map[string]any{"action": "search", "query": "가짜 목록", "role": "item", "reason": "목록"})
	act(map[string]any{"action": "inspect", "pk": pk})
	sample := func(params map[string]any) string {
		return act(map[string]any{"action": "sample", "sample": map[string]any{"pk": pk, "delivery": "api", "operation": "items", "params": params, "rowPath": "/items"}})
	}
	attempts := func() int { list, _ := state["sampleAttempts"].([]any); return len(list) }
	if raw := sample(map[string]any{"name": "가", "Agency-Pass": "typed-by-the-model"}); strings.Contains(raw, "typed-by-the-model") || attempts() != 0 {
		t.Fatalf("직접 넣은 인증키가 goal 기록에 남았습니다: %s", raw)
	}
	last := func() map[string]any { return state["sampleAttempts"].([]any)[attempts()-1].(map[string]any) }
	raw = sample(map[string]any{"name": "limited"})
	if gaps, _ := state["gaps"].([]any); attempts() != 1 || last()["status"] != "failed" || len(gaps) == 0 {
		t.Fatalf("기관이 알린 실패가 실패로 남지 않았습니다: %s", raw)
	}
	raw = sample(map[string]any{"name": "가"})
	if attempts() != 2 || last()["status"] != "acquired" {
		t.Fatalf("정상 요청이 기록되지 않아 위 거부를 확인할 수 없습니다: %s", raw)
	}
	if seen := state["observations"].([]any)[0].(map[string]any); !strings.HasSuffix(fmt.Sprint(seen["sourceUrl"]), page) {
		t.Fatalf("관측에 원문 주소가 없습니다: %v", seen)
	}

	apicall.UseOnlyFixtureAgency(t)
	if check := doctor.AdapterCheck(context.Background(), client, portal.URL); check.Status != doctor.StatusOK || !strings.Contains(check.Detail, "fixture-agency@r1") {
		t.Fatalf("doctor: %+v", check)
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func callTool(t *testing.T, session *mcp.ClientSession, name string, args map[string]any) (map[string]any, string, bool) {
	t.Helper()
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(res)
	for _, stored := range []string{fixtureAgencyKey, typedStoredKey} {
		if strings.Contains(string(raw), stored) {
			t.Fatalf("%s 결과에 보관한 인증키가 있습니다", name)
		}
	}
	structured, _ := json.Marshal(res.StructuredContent)
	var out map[string]any
	_ = json.Unmarshal(structured, &out)
	return out, string(raw), res.IsError
}
