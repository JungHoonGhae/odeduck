package apicall_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JungHoonGhae/odeduck/internal/apicall"
	"github.com/JungHoonGhae/odeduck/internal/fetch"
)

// 기관마다 주소 인식, 요청(주소·헤더·쿼리·인증키 위치), 답 풀이, 오류 문구를 합성 응답으로 고정한다.
// 이미 붙어 있는 기관의 동작만 적으므로 새 기관을 붙여도 이 파일은 바뀌지 않는다.
var updateProviderGolden = flag.Bool("update-provider-golden", false, "rewrite testdata/external-providers.golden.json")

const (
	safetyLink = "https://www.safetykorea.kr/release/openapi"
	foodLink   = "https://www.foodsafetykorea.go.kr/api/openApiInfo.do?svc_no=I-0040"
	vworldLink = "https://www.vworld.kr/dev/"
	dartLink   = "http://opendart.fss.or.kr/guide/detail.do?apiGrpCd=DS001&apiId=2019001"
	seoulLink  = "https://data.seoul.go.kr/dataList/OA-15799/A/1/datasetView.do"
)

// 모두 합성 값이다. +와 /는 헤더·쿼리에 놓일 때의 이스케이프까지 확인하려고 넣었다.
var fixtureKeys = map[string]string{
	"safetykorea": "SAFETY-FIXTURE+KEY/1", "foodsafetykorea": "FOOD_FIXTURE-1",
	"vworld": "VWORLD-FIXTURE+KEY/1", "opendart": dartKey,
}

type fixtureCredentials struct{ key, domain string }

func (fixtureCredentials) DataGoKR(context.Context) (string, error) {
	return "", errors.New("LINK 호출이 data.go.kr 인증키를 읽었습니다")
}
func (fixtureCredentials) InvalidateDataGoKR() {}
func (c fixtureCredentials) External(_ context.Context, provider, _ string) (string, string, error) {
	if c.key != "" {
		return c.key, c.domain, nil
	}
	return fixtureKeys[provider], c.domain, nil
}

type providerCall struct {
	name, link, op string
	params         map[string]string
	key, domain    string
	status         int
	contentType    string
	body           string
	doc            string // FoodSafetyKorea 요청인자 문서
	docStatus      int
	transportError bool
}

type providerTrace struct {
	Requests []string `json:"requests,omitempty"`
	Result   any      `json:"result,omitempty"`
	Error    string   `json:"error,omitempty"`
	Kind     string   `json:"kind,omitempty"`
}

const foodDocument = `<html><body><input id="svc_no" value="I-0040"><table><caption> 요청인자 </caption><tbody>
<tr><td>1</td><td>keyId</td><td>필수</td><td>인증키</td></tr><tr><td>2</td><td>serviceId</td><td>필수</td><td>서비스</td></tr>
<tr><td>3</td><td>dataType</td><td>필수</td><td>형식</td></tr><tr><td>4</td><td>startIdx</td><td>필수</td><td>시작</td></tr>
<tr><td>5</td><td>endIdx</td><td>필수</td><td>끝</td></tr><tr><td>6</td><td>PRMS_DT</td><td>선택</td><td>허가일자</td></tr>
<tr><td>7</td><td>BSSH_NM</td><td>선택</td><td>업소명</td></tr></tbody></table></body></html>`

// linkPortal은 pk 하나가 LINK 주소 하나를 가리키는 최소 포털이다.
func linkPortal(t *testing.T, links map[string]string) *httptest.Server {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/tcs/dss/selectApiLinkUrl.do" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"status": true, "linkUrl": links[r.URL.Query().Get("publicDataPk")]})
			return
		}
		fmt.Fprint(w, `<h1 class="h-tit">LINK</h1><ul><li><strong class="key">API 유형</strong><div class="value">LINK</div></li></ul>`)
	}))
	t.Cleanup(server.Close)
	return server
}

func errorKind(err error) string {
	for name, target := range map[string]error{
		"ErrExternalProvider": apicall.ErrExternalProvider, "ErrExternalRedirect": apicall.ErrExternalRedirect,
		"ErrHTTPStatus": apicall.ErrHTTPStatus, "ErrResponseTooLarge": fetch.ErrResponseTooLarge,
	} {
		if errors.Is(err, target) {
			return name
		}
	}
	return ""
}

func traceProviderCall(t *testing.T, tc providerCall) providerTrace {
	t.Helper()
	const pk = "90000001"
	portal := linkPortal(t, map[string]string{pk: tc.link})
	var key string
	hide := func(s string) string {
		for _, form := range [][2]string{{url.QueryEscape(key), "{QUERY-KEY}"}, {url.PathEscape(key), "{PATH-KEY}"}, {key, "{KEY}"}} {
			if key != "" {
				s = strings.ReplaceAll(s, form[0], form[1])
			}
		}
		return s
	}
	var trace providerTrace
	transport := roundTrip(func(r *http.Request) (*http.Response, error) {
		headers, _ := json.Marshal(r.Header)
		trace.Requests = append(trace.Requests, hide(r.Method+" "+r.URL.String()+" "+string(headers)))
		status, contentType, body := tc.status, tc.contentType, tc.body
		if r.URL.Host == "www.foodsafetykorea.go.kr" {
			status, contentType, body = tc.docStatus, "text/html", tc.doc
			if body == "" {
				body = foodDocument
			}
		} else if tc.transportError {
			return nil, fmt.Errorf("dial %s %s %s", key, url.PathEscape(key), url.QueryEscape(key))
		}
		if status == 0 {
			status = 200
		}
		if contentType == "" {
			contentType = "application/json"
		}
		return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {contentType}, "Location": {"https://other.example/"}},
			Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})
	client := fetch.New(fetch.WithDelay(0))
	spec, err := apicall.Describe(context.Background(), client, portal.URL, pk)
	if err != nil {
		t.Fatal(err)
	}
	if key = tc.key; key == "" && spec.Handoff.Contract != nil {
		key = fixtureKeys[spec.Handoff.Contract.AdapterID]
	}
	caller := apicall.NewDatasetCallerWithTransport(client, portal.URL, fixtureCredentials{tc.key, tc.domain}, transport)
	result, err := caller.Call(context.Background(), apicall.DatasetCallRequest{PK: pk, Operation: tc.op, Params: tc.params})
	if err != nil {
		trace.Error, trace.Kind = strings.ReplaceAll(err.Error(), portal.URL, "{PORTAL}"), errorKind(err)
	}
	if result != nil {
		result.SourceURL, result.RetrievedAt = "", ""
		trace.Result = result
	}
	surfaced, _ := json.Marshal([]any{trace.Result, trace.Error})
	if strings.TrimSpace(key) != "" && (strings.Contains(string(surfaced), key) || strings.Contains(string(surfaced), url.QueryEscape(key))) {
		t.Errorf("%s: 결과나 오류에 인증키가 있습니다", tc.name)
	}
	return trace
}

func zipFixture(t *testing.T, files ...string) string {
	t.Helper()
	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	for i, content := range files {
		file, err := archive.Create(fmt.Sprintf("%d.xml", i))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprint(file, content)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func providerCalls(t *testing.T) []providerCall {
	type p = map[string]string
	food := func(extra p) p {
		params := p{"dataType": "json", "startIdx": "1", "endIdx": "10"}
		for name, value := range extra {
			params[name] = value
		}
		return params
	}
	feature := func(extra p) p {
		params := p{"geomFilter": "POINT(127 37)"}
		for name, value := range extra {
			params[name] = value
		}
		return params
	}
	list := func(extra p) p {
		params := p{"corp_code": "00000001", "bgn_de": "20260101", "end_de": "20261230"}
		for name, value := range extra {
			params[name] = value
		}
		return params
	}
	const (
		vData, vAddress = vworldLink + "v4dv_2ddataguide2_s002.do?svcIde=adsigg", vworldLink + "v4dv_geocoderguide2_s001.do"
		vSearch, vOGC   = vworldLink + "v4dv_search2_s001.do", vworldLink + "v4dv_wmsguide2_s001.do"
		vOK             = `{"response":{"status":"OK","result":{"n":1}}}`
		foodOK          = `{"I-0040":{"total_count":"1","RESULT":{"CODE":"INFO-000","MSG":"정상"}}}`
		companies       = `<result><list><corp_code> 00000001 </corp_code><corp_name>(주)가상 전자</corp_name><stock_code> </stock_code><modify_date>20260101</modify_date></list><list><corp_code>00000002</corp_code><corp_name>가상전자부품</corp_name></list></result>`
	)
	address := p{"type": "road", "address": "판교로 242+1&x"}
	getMap := p{"layers": "lt_c_adsigg", "bbox": "37,127,38,128", "width": "256", "height": "256"}
	info := p{"layers": "x", "bbox": "1,2,3,4", "width": "1", "height": "1", "query_layers": "x", "i": "0", "j": "0"}
	with := func(base p, name, value string) p {
		params := p{}
		for k, v := range base {
			params[k] = v
		}
		if value == "" {
			delete(params, name)
		} else {
			params[name] = value
		}
		return params
	}
	calls := []providerCall{
		{name: "safety/certificationList", link: safetyLink, op: "certificationList", params: p{"conditionKey": "productName", "conditionValue": "완구 A+B"}, body: `{"resultCode":"2000","resultData":[{"certNum":"SU1"}]}`},
		{name: "safety/certificationDetail", link: safetyLink, op: "certificationDetail", params: p{"certNum": "SU123"}, body: `{"resultCode":2000}`},
		{name: "safety/recallList", link: safetyLink, op: "recallList", params: p{"conditionKey": "barcodeNum", "conditionValue": "1"}, body: `{"resultCode":"2000"}`},
		{name: "safety/recallDetail", link: safetyLink, op: "recallDetail", params: p{"recallUid": "3802"}, body: `{"resultCode":"2000"}`},
		{name: "safety/fRecallList", link: safetyLink, op: "fRecallList", params: p{"conditionKey": "fRecallUid", "conditionValue": "1"}, body: `{"resultCode":"2000"}`},
		{name: "safety/op missing", link: safetyLink},
		{name: "safety/op unknown", link: safetyLink, op: "nope"},
		{name: "safety/enum", link: safetyLink, op: "recallList", params: p{"conditionKey": "nope", "conditionValue": "1"}},
		{name: "safety/param count", link: safetyLink, op: "certificationDetail", params: p{"certNum": "1", "other": "x"}},
		{name: "safety/param name", link: safetyLink, op: "certificationDetail", params: p{"other": "x"}},
		{name: "safety/param newline", link: safetyLink, op: "certificationDetail", params: p{"certNum": "a\nb"}},
		{name: "safety/param long", link: safetyLink, op: "certificationDetail", params: p{"certNum": strings.Repeat("x", 4097)}},
		{name: "safety/provider error", link: safetyLink, op: "certificationDetail", params: p{"certNum": "1"}, body: `{"resultCode":"4000","resultMsg":"인증 실패"}`},
		{name: "safety/no code", link: safetyLink, op: "certificationDetail", params: p{"certNum": "1"}, body: `{"message":"x"}`},

		{name: "food/list json", link: foodLink, params: food(p{"PRMS_DT": "2026 01/01", "BSSH_NM": "가&나=다"}), body: foodOK},
		{name: "food/list xml", link: foodLink, op: "list", params: food(p{"dataType": "XML"}), contentType: "application/xml", body: `<I-0040><RESULT><CODE>INFO-000</CODE></RESULT></I-0040>`},
		{name: "food/bare result", link: foodLink, params: food(nil), body: `{"RESULT":{"CODE":"INFO-000"}}`},
		{name: "food/op unknown", link: foodLink, op: "detail", params: food(nil)},
		{name: "food/type", link: foodLink, params: food(p{"dataType": "yaml"})},
		{name: "food/range", link: foodLink, params: food(p{"endIdx": "1001"})},
		{name: "food/start", link: foodLink, params: food(p{"startIdx": "0"})},
		{name: "food/injected", link: foodLink, params: food(p{"keyId": "x"})},
		{name: "food/undocumented filter", link: foodLink, params: food(p{"NOPE": "x"})},
		{name: "food/empty filter", link: foodLink, params: food(p{"PRMS_DT": " "})},
		{name: "food/key shape", link: foodLink, params: food(nil), key: "FOOD FIXTURE/1"},
		{name: "food/provider error", link: foodLink, params: food(nil), body: `{"I-0040":{"RESULT":{"CODE":"ERROR-503","MSG":"점검"}}}`},
		{name: "food/no code", link: foodLink, params: food(nil), body: `{"x":{}}`},
		{name: "food/doc http", link: foodLink, params: food(nil), docStatus: 503},
		{name: "food/doc redirect", link: foodLink, params: food(nil), docStatus: 302},
		{name: "food/doc service", link: foodLink, params: food(nil), doc: `<input id="svc_no" value="OTHER">`},
		{name: "food/doc table", link: foodLink, params: food(nil), doc: `<input id="svc_no" value="I-0040"><table><caption>응답결과</caption></table>`},
		{name: "food/doc oversize", link: foodLink, params: food(nil), doc: strings.Repeat("x", int(fetch.DefaultMaxResponseBytes)+1)},

		{name: "vworld/data", link: vData, params: feature(p{"size": "10", "page": "2", "format": "json"}), domain: "https://example.com/map?a=1", body: vOK},
		{name: "vworld/address", link: vAddress, params: address, body: vOK},
		{name: "vworld/address flat xml", link: vAddress, params: address, contentType: "application/xml", body: `<response><status>ok</status></response>`},
		{name: "vworld/search", link: vSearch, params: p{"type": "district", "query": "삼평동", "category": "L4"}, body: vOK},
		{name: "vworld/wms.GetMap", link: vOGC, op: "wms.GetMap", params: with(getMap, "transparent", "TRUE"), contentType: "image/png", body: "PNG"},
		{name: "vworld/wms.GetCapabilities", link: vOGC, op: "wms.GetCapabilities", contentType: "application/xml", body: `<WMS_Capabilities/>`},
		{name: "vworld/wms.GetFeatureInfo", link: vOGC, op: "wms.GetFeatureInfo", params: info, contentType: "application/xml", body: `<FeatureInfoResponse/>`},
		{name: "vworld/wfs.GetFeature", link: vOGC, op: "wfs.GetFeature", params: p{"typename": "x", "count": "10"}, contentType: "application/xml", body: `<wfs:FeatureCollection xmlns:wfs="u"/>`},
		{name: "vworld/wfs.GetCapabilities", link: vOGC, op: "wfs.GetCapabilities", contentType: "application/xml", body: `<WFS_Capabilities/>`},
		{name: "vworld/domain", link: vAddress, params: address, domain: "javascript:alert(1)"},
		{name: "vworld/key newline", link: vAddress, params: address, key: "VWORLD\nFIXTURE"},
		{name: "vworld/no filter", link: vData, params: p{"size": "1"}},
		{name: "vworld/category", link: vSearch, params: p{"type": "address", "query": "x"}},
		{name: "vworld/injected key", link: vAddress, params: with(address, "key", "x")},
		{name: "vworld/injected data", link: vData, params: feature(p{"data": "OTHER"})},
		{name: "vworld/unknown param", link: vAddress, params: with(address, "nope", "x")},
		{name: "vworld/empty param", link: vAddress, params: with(address, "crs", " ")},
		{name: "vworld/enum", link: vAddress, params: with(address, "type", "nope")},
		{name: "vworld/enum upper case", link: vAddress, params: with(address, "type", "ROAD"), body: vOK},
		{name: "vworld/required", link: vAddress, params: with(address, "address", "")},
		{name: "vworld/size", link: vData, params: feature(p{"size": "1001"})},
		{name: "vworld/page", link: vData, params: feature(p{"page": "0"})},
		{name: "vworld/width", link: vOGC, op: "wms.GetMap", params: with(getMap, "width", "2049")},
		{name: "vworld/height", link: vOGC, op: "wms.GetMap", params: with(getMap, "height", "0")},
		{name: "vworld/feature_count", link: vOGC, op: "wms.GetFeatureInfo", params: with(info, "feature_count", "1001")},
		{name: "vworld/i", link: vOGC, op: "wms.GetFeatureInfo", params: with(info, "i", "-1")},
		{name: "vworld/maxfeatures", link: vOGC, op: "wfs.GetFeature", params: p{"typename": "x", "maxfeatures": "1001"}},
		{name: "vworld/count", link: vOGC, op: "wfs.GetFeature", params: p{"typename": "x", "count": "x"}},
		{name: "vworld/startindex", link: vOGC, op: "wfs.GetFeature", params: p{"typename": "x", "startindex": "-1"}},
		{name: "vworld/provider error", link: vAddress, params: address, body: `{"response":{"status":"ERROR","error":{"code":"INVALID_KEY"}}}`},
		{name: "vworld/no status", link: vAddress, params: address, body: `{"x":1}`},
		{name: "vworld/ogc json ok", link: vOGC, op: "wfs.GetFeature", params: p{"typename": "x"}, body: vOK},
		{name: "vworld/ogc json error", link: vOGC, op: "wfs.GetFeature", params: p{"typename": "x"}, body: `{"response":{"status":"ERROR","error":"x"}}`},
		{name: "vworld/ogc exception", link: vOGC, op: "wfs.GetFeature", params: p{"typename": "x"}, contentType: "application/xml", body: `<o:ExceptionReport xmlns:o="u"/>`},
		{name: "vworld/ogc wrong root", link: vOGC, op: "wfs.GetFeature", params: p{"typename": "x"}, contentType: "application/xml", body: `<Other/>`},
		{name: "vworld/not implemented", link: vworldLink + "v4dv_wmtsguide_s001.do"},
		{name: "vworld/unreviewed data", link: vworldLink + "v4dv_2ddataguide2_s002.do?svcIde=unreviewed"},

		{name: "dart/findCompany", link: dartLink, op: "findCompany", params: p{"corp_name": "주식회사 가상전자"}, contentType: "application/x-msdownload", body: zipFixture(t, companies)},
		{name: "dart/findCompany none", link: dartLink, op: "findCompany", params: p{"corp_name": "없는회사"}, contentType: "application/x-msdownload", body: zipFixture(t, companies)},
		{name: "dart/findCompany two files", link: dartLink, op: "findCompany", params: p{"corp_name": "가상"}, contentType: "application/x-msdownload", body: zipFixture(t, companies, companies)},
		{name: "dart/findCompany empty", link: dartLink, op: "findCompany", params: p{"corp_name": "가상"}, contentType: "application/x-msdownload", body: zipFixture(t, "<result/>")},
		{name: "dart/findCompany broken", link: dartLink, op: "findCompany", params: p{"corp_name": "가상"}, contentType: "application/x-msdownload", body: "PK\x03\x04broken"},
		{name: "dart/findCompany key in archive", link: dartLink, op: "findCompany", params: p{"corp_name": "가상"}, contentType: "application/x-msdownload", body: zipFixture(t, strings.ReplaceAll(companies, "부품", dartKey))},
		{name: "dart/findCompany status error", link: dartLink, op: "findCompany", params: p{"corp_name": "가상"}, contentType: "application/xml", body: `<result><status>010</status><message>등록되지 않은 키</message></result>`},
		{name: "dart/findCompany status ok", link: dartLink, op: "findCompany", params: p{"corp_name": "가상"}, body: `{"status":"000","message":"정상"}`},
		{name: "dart/company", link: dartLink, op: "company", params: p{"corp_code": "00000001"}, body: `{"status":"000","corp_name":"가상"}`},
		{name: "dart/list", link: dartLink, op: "list", params: list(p{"page_no": "2", "page_count": "100", "last_reprt_at": "Y", "pblntf_ty": "A"}), body: `{"status":"000","list":[{"rcept_no":"20260401000002"},{"rcept_no":"bad"}]}`},
		{name: "dart/list no data", link: dartLink, op: "list", params: list(nil), body: `{"status":"013","message":"없음"}`},
		{name: "dart/list limited", link: dartLink, op: "list", params: list(nil), body: `{"status":"020","message":"초과"}`},
		{name: "dart/list missing", link: dartLink, op: "list", params: list(nil), body: `{"status":"000"}`},
		{name: "dart/no status", link: dartLink, op: "list", params: list(nil), body: `{}`},
		{name: "dart/key shape", link: dartLink, op: "list", params: list(nil), key: "DART-FIXTURE"},
		{name: "dart/required", link: dartLink, op: "company"},
		{name: "dart/injected key", link: dartLink, op: "list", params: list(p{"crtfc_key": "x"})},
		{name: "dart/pattern", link: dartLink, op: "company", params: p{"corp_code": "1"}},
		{name: "dart/page_no", link: dartLink, op: "list", params: list(p{"page_no": "0"})},
		{name: "dart/page_count", link: dartLink, op: "list", params: list(p{"page_count": "101"})},
		{name: "dart/form only", link: dartLink, op: "findCompany", params: p{"corp_name": "(주)"}},

		{name: "seoul/blocked", link: seoulLink, params: p{"x": "y"}},
	}
	// 공통 안전 규칙은 모든 기관에서 같은 답을 내야 한다.
	for _, base := range []providerCall{
		{name: "safety", link: safetyLink, op: "certificationDetail", params: p{"certNum": "1"}},
		{name: "food", link: foodLink, params: food(nil)},
		{name: "vworld", link: vAddress, params: address},
		{name: "dart", link: dartLink, op: "company", params: p{"corp_code": "00000001"}},
	} {
		key := fixtureKeys[map[string]string{"safety": "safetykorea", "food": "foodsafetykorea", "vworld": "vworld", "dart": "opendart"}[base.name]]
		for _, variant := range []struct {
			name string
			edit func(*providerCall)
		}{
			{"redirect", func(c *providerCall) { c.status, c.body = 302, "moved" }},
			{"http error", func(c *providerCall) { c.status, c.body = 500, `{"message":"down"}` }},
			{"oversize", func(c *providerCall) { c.body = strings.Repeat("x", int(fetch.DefaultMaxResponseBytes)+1) }},
			{"text", func(c *providerCall) { c.contentType, c.body = "text/plain", "hello" }},
			{"echo", func(c *providerCall) { c.body = `{"value":"` + key + `"}` }},
			{"echo escaped", func(c *providerCall) { c.body = fmt.Sprintf(`{"value":"\u%04x%s"}`, key[0], key[1:]) }},
			{"echo redirect", func(c *providerCall) { c.status, c.body = 302, url.QueryEscape(key) }},
			{"echo content type", func(c *providerCall) { c.contentType, c.body = "text/plain;x="+key, "hello" }},
			{"transport error", func(c *providerCall) { c.transportError = true }},
			{"blank key", func(c *providerCall) { c.key = " " }},
		} {
			call := base
			call.name += "/common " + variant.name
			variant.edit(&call)
			calls = append(calls, call)
		}
	}
	return calls
}

var providerLinks = []string{
	safetyLink, foodLink, dartLink, seoulLink,
	"http://www.foodsafetykorea.go.kr/api/openApiInfo.do?menu_grp=MENU_GRP31&menu_no=656&show_cnt=10&start_idx=1&svc_no=I-0040&svc_type_cd=API_TYPE06",
	"http://www.vworld.kr/dev/v4dv_2ddataguide2_s002.do?svcIde=cadastral",
	vworldLink + "v4dv_2ddataguide2_s002.do?svcIde=unreviewed",
	vworldLink + "v4dv_geocoderguide2_s001.do", vworldLink + "v4dv_search2_s001.do", vworldLink + "v4dv_wmsguide2_s001.do", vworldLink + "v4dv_opnws3dmap3guide_s001.do",
	"https://www.vworld.kr/dtna/dtna_apiSvcList_s001.do?searchKeyword=x", "https://www.vworld.kr/dtna/dtna_apiSvcFc_s001.do?apiNum=128",
	"http://data.seoul.go.kr/dataList/datasetView.do?infId=OA-12033&srvType=S&serviceKind=1&currentPageNo=1",
	"https://opendart.fss.or.kr/guide/detail.do?apiGrpCd=DS001&apiId=2019018",
	// 닮은 주소는 계약을 얻지 못한다.
	"http://www.safetykorea.kr/release/openapi", "https://www.vworld.kr/dev/unverified.do",
	"https://foodsafetykorea.go.kr/api/openApiInfo.do?svc_no=C005", "https://data.seoul.go.kr/dataList/OA-99999/A/1/datasetView.do",
	"https://opendart.fss.or.kr/guide/detail.do?apiGrpCd=DS002&apiId=2019001",
}

func TestExternalProviderBehaviorMatchesGolden(t *testing.T) {
	type golden struct {
		Inventory []apicall.ExternalProviderAdapterInfo `json:"inventory"`
		Handoffs  map[string]*apicall.ExternalHandoff   `json:"handoffs"`
		Calls     map[string]providerTrace              `json:"calls"`
	}
	const path = "testdata/external-providers.golden.json"
	got := golden{Handoffs: map[string]*apicall.ExternalHandoff{}, Calls: map[string]providerTrace{}}
	for _, info := range apicall.ExternalProviderAdapters() {
		if _, existing := fixtureKeys[info.ID]; existing || info.ID == "seoul-open-data" {
			got.Inventory = append(got.Inventory, info)
		}
	}
	for _, link := range providerLinks {
		portal := linkPortal(t, map[string]string{"90000001": link})
		spec, err := apicall.Describe(context.Background(), fetch.New(fetch.WithDelay(0)), portal.URL, "90000001")
		if err != nil {
			t.Fatal(err)
		}
		got.Handoffs[link] = spec.Handoff
	}
	for _, tc := range providerCalls(t) {
		if _, duplicate := got.Calls[tc.name]; duplicate {
			t.Fatalf("이름이 겹칩니다: %s", tc.name)
		}
		got.Calls[tc.name] = traceProviderCall(t, tc)
	}
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", " ")
	if err := encoder.Encode(got); err != nil {
		t.Fatal(err)
	}
	if *updateProviderGolden {
		if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	gotLines, wantLines := strings.Split(out.String(), "\n"), strings.Split(strings.ReplaceAll(string(want), "\r\n", "\n"), "\n")
	for i := range min(len(gotLines), len(wantLines)) {
		if gotLines[i] != wantLines[i] {
			t.Fatalf("%s:%d\n got %s\nwant %s", path, i+1, gotLines[i], wantLines[i])
		}
	}
	if len(gotLines) != len(wantLines) {
		t.Fatalf("줄 수 = %d, want %d", len(gotLines), len(wantLines))
	}
}
