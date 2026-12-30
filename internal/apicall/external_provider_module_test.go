package apicall_test

import (
	"context"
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

// 새 기관은 파일 하나와 등록 한 곳으로 살펴보기, 키 보관, 호출, 기록 거부, 점검까지 이어진다.
func TestNewProviderNeedsOneModuleAndOneRegistration(t *testing.T) {
	const pk, secret = "99999999", "FIXTURE-AGENCY-PASS"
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
			if got := r.URL.String(); got != scope+"items.json?agency_pass="+secret+"&name=%EA%B0%80" {
				t.Errorf("요청 = %s", got)
			}
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"ok":true}`)), Request: r}, nil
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
	if _, raw, failed := callTool(t, tools, "inspect_dataset", map[string]any{"pk": pk}); failed || !strings.Contains(raw, "fixture-agency") || !strings.Contains(raw, scope) {
		t.Fatalf("살펴보기: %s", raw)
	}
	if out, raw, failed := callTool(t, tools, "call_api", map[string]any{"pk": pk, "params": map[string]any{"name": "가"}}); failed || fmt.Sprint(out["body"]) != "map[ok:true]" || strings.Contains(raw, secret) {
		t.Fatalf("호출: %s", raw)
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
		return act(map[string]any{"action": "sample", "sample": map[string]any{"pk": pk, "delivery": "api", "operation": "items", "params": params}})
	}
	attempts := func() int { list, _ := state["sampleAttempts"].([]any); return len(list) }
	if raw := sample(map[string]any{"name": "가", "Agency-Pass": "typed-by-the-model"}); strings.Contains(raw, "typed-by-the-model") || attempts() != 0 {
		t.Fatalf("직접 넣은 인증키가 goal 기록에 남았습니다: %s", raw)
	}
	if raw := sample(map[string]any{"name": "가"}); attempts() != 1 {
		t.Fatalf("정상 요청이 기록되지 않아 위 거부를 확인할 수 없습니다: %s", raw)
	}

	apicall.UseOnlyFixtureAgency(t)
	if check := doctor.AdapterCheck(context.Background(), client, portal.URL); check.Status != doctor.StatusOK || !strings.Contains(check.Detail, "fixture-agency@r1") {
		t.Fatalf("doctor: %+v", check)
	}
}
