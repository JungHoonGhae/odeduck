package apicall_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/odeduck/internal/apicall"
	"github.com/JungHoonGhae/odeduck/internal/catalog"
	"github.com/JungHoonGhae/odeduck/internal/fetch"
	"github.com/JungHoonGhae/odeduck/internal/mcpserver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	typedStoredKey = "a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1"
	typedKey       = "FAKE1234-TYPED-BY-THE-MODEL"
	typedVWorld    = "15101106" // geocoder guide
	typedSafety    = "15000002"
)

type typedKeyCredentials struct{ fixtureCredentials }

func (typedKeyCredentials) External(context.Context, string, string) (string, string, error) {
	return typedStoredKey, "", nil
}

func typedKeySession(t *testing.T) *mcp.ClientSession {
	t.Helper()
	apicall.UseFixtureAgency(t)
	portal := linkPortal(t, map[string]string{
		typedVWorld: "https://www.vworld.kr/dev/v4dv_geocoderguide2_s001.do",
		typedSafety: safetyLink,
	})
	if err := (&catalog.Catalog{SyncedAt: time.Now(), Type: "ALL", Source: catalog.SourceWeb, Entries: []catalog.Entry{
		{PK: typedVWorld, Title: "가짜 주소 목록", Org: "가짜 기관", SvcType: catalog.SvcLINK},
		{PK: typedSafety, Title: "가짜 인증 목록", Org: "가짜 기관", SvcType: catalog.SvcLINK},
	}}).Save(); err != nil {
		t.Fatal(err)
	}
	client := fetch.New(fetch.WithDelay(0))
	server := mcpserver.New(mcpserver.Deps{Fetch: client, BaseURL: portal.URL,
		Caller: apicall.NewDatasetCallerWithTransport(client, portal.URL, typedKeyCredentials{}, roundTrip(func(*http.Request) (*http.Response, error) {
			return nil, fmt.Errorf("offline")
		}))})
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

func TestGoalRefusesEveryRegisteredKeyWhereverItIsTyped(t *testing.T) {
	session := typedKeySession(t)
	started, raw, failed := callTool(t, session, "goal", map[string]any{"goal": "가짜 목록을 찾아 줘", "requireSemantic": false})
	if failed {
		t.Fatal(raw)
	}
	state := started["state"].(map[string]any)
	act := func(decision map[string]any) string {
		out, raw, _ := callTool(t, session, "goal", map[string]any{"sessionId": started["sessionId"], "revision": state["revision"], "fullState": true, "decision": decision})
		if next, ok := out["state"].(map[string]any); ok {
			state = next
		}
		return raw
	}
	count := func(name string) int { list, _ := state[name].([]any); return len(list) }
	act(map[string]any{"action": "define", "contract": map[string]any{
		"outcome": "가짜 목록", "region": "전국", "period": "2026년", "coverage": "sample",
		"roles":   []any{map[string]any{"id": "item", "description": "가짜 목록"}},
		"outputs": []any{map[string]any{"id": "name", "role": "item", "type": "string", "description": "이름"}}}})
	act(map[string]any{"action": "search", "query": "가짜 목록", "role": "item"})
	act(map[string]any{"action": "inspect", "pk": typedVWorld})
	act(map[string]any{"action": "inspect", "pk": typedSafety})

	sample := func(pk, op string, params map[string]any, rowPath string) map[string]any {
		return map[string]any{"action": "sample", "sample": map[string]any{"pk": pk, "delivery": "api", "operation": op, "params": params, "rowPath": rowPath}}
	}
	refused := map[string]map[string]any{
		"search query":        {"action": "search", "query": "목록 agency_pass=" + typedKey, "role": "item"},
		"reason":              {"action": "search", "query": "새 목록", "role": "item", "reason": "AuthKey: " + typedKey},
		"inspected pk":        {"action": "inspect", "pk": "keyId=" + typedKey},
		"action":              {"action": "agency_pass=" + typedKey},
		"operation":           sample(typedSafety, "agency_pass="+typedKey, map[string]any{}, ""),
		"row path":            sample(typedSafety, "certificationList", map[string]any{}, "/agency_pass="+typedKey),
		"param value":         sample(typedSafety, "certificationList", map[string]any{"conditionKey": "agency_pass=" + typedKey}, ""),
		"encoded param value": sample(typedSafety, "certificationList", map[string]any{"conditionKey": "5% agency_pass%253D" + typedKey}, ""),
		"param name text":     sample(typedSafety, "certificationList", map[string]any{"agency_pass=" + typedKey: "x"}, ""),
		"VWorld key value":    sample(typedVWorld, "GetCoord", map[string]any{"address": "판교로&key=" + typedKey}, ""),
	}
	for _, name := range []string{"agency_pass", "keyId", "AuthKey", "key", "KEY", "Key-ID"} {
		refused["param "+name] = sample(typedSafety, "certificationList", map[string]any{name: typedKey}, "")
	}
	for name, decision := range refused {
		t.Run(name, func(t *testing.T) {
			attempts, searches := count("sampleAttempts"), count("searches")
			raw := act(decision)
			if strings.Contains(raw, typedKey) || count("sampleAttempts") != attempts || count("searches") != searches {
				t.Fatalf("직접 넣은 인증키가 기록됐습니다: %s", raw)
			}
			if !strings.Contains(raw, "provider-key set") {
				t.Fatalf("저장할 곳을 알려 주지 않습니다: %s", raw)
			}
		})
	}

	// 이름이 key인 값은 VWorld가 아닌 자료에서는 평범한 주소의 일부다.
	before := count("sampleAttempts")
	if raw := act(sample(typedSafety, "certificationList", map[string]any{"conditionKey": "https://news.example/view.php?key=20240208010004362"}, "")); count("sampleAttempts") != before+1 {
		t.Fatalf("정상 입력이 막혔습니다: %s", raw)
	}
	if raw, _, failed := callTool(t, session, "goal", map[string]any{"goal": "인증 agency_pass=" + typedKey, "requireSemantic": false}); !failed {
		t.Fatalf("목표 글의 인증키가 기록됐습니다: %v", raw)
	}
}

func TestCallErrorsDoNotRepeatATypedKey(t *testing.T) {
	session := typedKeySession(t)
	for _, tt := range []struct {
		name, pk, op string
		params       map[string]any
		want         string
	}{
		{"value", typedSafety, "certificationList", map[string]any{"conditionKey": "agency_pass=" + typedKey, "conditionValue": "x"}, "conditionKey"},
		{"encoded value", typedSafety, "certificationList", map[string]any{"conditionKey": "agency_pass%3D" + typedKey, "conditionValue": "x"}, "conditionKey"},
		{"JSON value", typedSafety, "certificationList", map[string]any{"conditionKey": `{"agency_pass":"` + typedKey + `"}`, "conditionValue": "x"}, "conditionKey"},
		{"stored key", typedSafety, "certificationList", map[string]any{"conditionKey": typedStoredKey, "conditionValue": "x"}, "conditionKey"},
		{"param name", typedVWorld, "GetCoord", map[string]any{"address": "판교로 242", "type": "road", "agency_pass=" + typedKey: "x"}, "요청변수"},
		{"operation", typedSafety, "agency_pass=" + typedKey, map[string]any{}, "operation"},
		{"VWorld value", typedVWorld, "GetCoord", map[string]any{"address": "판교로 242", "type": "key=" + typedKey}, "type"},
		{"VWorld operation", typedVWorld, "key=" + typedKey, map[string]any{}, "operation"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, raw, failed := callTool(t, session, "call_api", map[string]any{"pk": tt.pk, "op": tt.op, "params": tt.params})
			if !failed || strings.Contains(raw, typedKey) || strings.Contains(raw, typedStoredKey) || !strings.Contains(raw, tt.want) {
				t.Fatalf("오류 문구 = %s", raw)
			}
		})
	}
	// 등록된 이름이 없는 잘못된 값은 고칠 수 있게 그대로 보여 준다.
	if _, raw, _ := callTool(t, session, "call_api", map[string]any{"pk": typedSafety, "op": "certificationList", "params": map[string]any{"conditionKey": "잘못된값", "conditionValue": "x"}}); !strings.Contains(raw, "잘못된값") {
		t.Fatalf("형식 오류가 값을 숨겼습니다: %s", raw)
	}
}

func TestHoldsExternalKeyFollowsTheRegistry(t *testing.T) {
	for _, text := range []string{
		"AuthKey=" + typedKey, "KEY-ID : " + typedKey, `{\"keyId\":\"` + typedKey + `\"}`, "AuthKey " + typedKey,
		"https://www.safetykorea.kr/openapi/api/x.json?a=1&AuthKey=" + typedKey, url.QueryEscape(url.QueryEscape("keyId=" + typedKey)),
		"https://api.vworld.kr/req/address?key=" + typedKey, "https://API.vworld.kr.:443/req/address?domain=http://site.example/map&key=" + typedKey, "https://api.vworld.kr?key=" + typedKey,
		"VWorld 호출은 key=" + typedKey,
	} {
		if !apicall.HoldsExternalKey(text) {
			t.Errorf("놓침: %s", text)
		}
	}
	for _, text := range []string{
		"keyId, corp_code", "api/keyId/serviceId/dataType", "keyId는 path에 놓입니다", "key identifier representing regions", "agency_pass는 요청변수가 아닙니다",
		// 카탈로그 설명에 실제로 있는 주소.
		"https://www.sejong.go.kr/stat/stats/mthpr/form.do?key=1911210358974", "https://www.asiatoday.co.kr/kn/view.php?key=20240208010004362",
		"join key: administrative_code", "key=20240208010004362",
	} {
		if apicall.HoldsExternalKey(text) {
			t.Errorf("정상 글을 막음: %s", text)
		}
	}
	if !apicall.HoldsExternalKey("key="+typedKey, "vworld") || apicall.HoldsExternalKey("key="+typedKey, "safetykorea") || apicall.HoldsExternalKey("https://news.example/?key=20240208010004362", "vworld") {
		t.Error("이름이 key인 값은 그 기관에만 적용해야 합니다")
	}
	if apicall.HoldsExternalKey("agency_pass=" + typedKey) {
		t.Fatal("등록 전 이름이 막혔습니다")
	}
	apicall.UseFixtureAgency(t)
	for _, text := range []string{"agency_pass=" + typedKey, "AGENCY-PASS : " + typedKey, "https://api.agency.example/v1/items.json?a=1&agency_pass=" + typedKey} {
		if !apicall.HoldsExternalKey(text) {
			t.Errorf("등록한 이름이 막히지 않았습니다: %s", text)
		}
	}
}
