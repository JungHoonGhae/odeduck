// Providers not yet moved to an externalProvider module. Removed with the last one.
package apicall

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/JungHoonGhae/odeduck/internal/fetch"
)

var safetyKorea = externalProvider{
	ExternalProviderAdapterInfo: ExternalProviderAdapterInfo{
		ID: "safetykorea", Revision: 2, Provider: "SafetyKorea",
		Canaries: []ExternalProviderAdapterCanary{
			{Variant: "openapi-hub", PK: "15116894", URL: "https://www.safetykorea.kr/release/openapi"},
		},
	},
	auth:           ExternalAuthContract{Type: "api_key", Placement: "header", Name: "AuthKey", CredentialScope: "https://www.safetykorea.kr/openapi/api/"},
	keyListedFirst: true,
	contractFor:    safetyKoreaAdapter{}.ContractFor,
}

var vWorld = externalProvider{
	ExternalProviderAdapterInfo: ExternalProviderAdapterInfo{
		ID: "vworld", Revision: 3, Provider: "VWorld",
		Canaries: []ExternalProviderAdapterCanary{
			{Variant: "2d-data-legacy", PK: "15056910", URL: "http://www.vworld.kr/dev/v4dv_2ddataguide2_s002.do?svcIde=cadastral"},
			{Variant: "geocoder-guide", PK: "15101106", URL: "https://www.vworld.kr/dev/v4dv_geocoderguide2_s001.do"},
			{Variant: "wms-guide", PK: "15057570", URL: "https://www.vworld.kr/dev/v4dv_wmsguide2_s001.do"},
			{Variant: "search-guide", PK: "15058799", URL: "https://www.vworld.kr/dev/v4dv_search2_s001.do"},
			{Variant: "data-service-list", PK: "15124014", URL: "https://www.vworld.kr/dtna/dtna_apiSvcList_s001.do?searchKeyword=%EA%B0%9C%EB%B3%84%EA%B3%B5%EC%8B%9C%EC%A7%80%EA%B0%80"},
		},
	},
	auth:         ExternalAuthContract{Type: "api_key", Placement: "query", Name: "key", CredentialScope: "https://api.vworld.kr/req/"},
	keyHasDomain: true,
	contractFor:  vWorldAdapter{}.ContractFor,
}

var openDART = externalProvider{
	ExternalProviderAdapterInfo: ExternalProviderAdapterInfo{
		ID: "opendart", Revision: 1, Provider: "OpenDART",
		Canaries: []ExternalProviderAdapterCanary{
			{Variant: "corp-code-guide", PK: "15060603", URL: "http://opendart.fss.or.kr/guide/detail.do?apiGrpCd=DS001&apiId=2019018"},
			{Variant: "company-guide", PK: "15034604", URL: "http://opendart.fss.or.kr/guide/detail.do?apiGrpCd=DS001&apiId=2019002"},
			{Variant: "list-guide", PK: "3075133", URL: "http://opendart.fss.or.kr/guide/detail.do?apiGrpCd=DS001&apiId=2019001"},
		},
	},
	auth:        ExternalAuthContract{Type: "api_key", Placement: "query", Name: "crtfc_key", CredentialScope: "https://opendart.fss.or.kr/api/"},
	contractFor: openDARTAdapter{}.ContractFor,
}

var seoulOpenData = externalProvider{
	ExternalProviderAdapterInfo: ExternalProviderAdapterInfo{
		ID: "seoul-open-data", Revision: 2, Provider: "Seoul Open Data Plaza",
		Canaries: []ExternalProviderAdapterCanary{
			{Variant: "metro-legacy", PK: "15058052", URL: "http://data.seoul.go.kr/dataList/datasetView.do?infId=OA-12764&srvType=A&serviceKind=1&currentPageNo=1"},
			{Variant: "metro-current", PK: "15125683", URL: "https://data.seoul.go.kr/dataList/OA-15799/A/1/datasetView.do"},
			{Variant: "general-legacy", PK: "15044244", URL: "http://data.seoul.go.kr/dataList/datasetView.do?infId=OA-12033&srvType=S&serviceKind=1&currentPageNo=1"},
			{Variant: "general-current", PK: "15058404", URL: "http://data.seoul.go.kr/dataList/OA-15442/S/1/datasetView.do"},
		},
	},
	contractFor: seoulOpenDataAdapter{}.ContractFor,
}

func (c *ExternalCaller) callLegacy(ctx context.Context, contract *ExternalContract, operation string, params map[string]string, credential ExternalCredential) (*CallResult, error) {
	var req *http.Request
	var err error
	switch contract.AdapterID {
	case "safetykorea":
		req, err = buildSafetyKoreaRequest(ctx, contract, operation, params, credential)
	case "vworld":
		req, err = buildVWorldRequest(ctx, contract, operation, params, credential)
	case "opendart":
		req, err = buildOpenDARTRequest(ctx, contract, operation, params, credential)
	default:
		return nil, fmt.Errorf("provider adapter %q의 자동 호출은 구현되지 않았습니다", contract.AdapterID)
	}
	if err != nil {
		return nil, err
	}
	result, err := c.do(req, credential.Key)
	if err != nil {
		return result, err
	}
	if contract.AdapterID == "opendart" {
		finishErr := finishOpenDART(operation, params, result)
		// The company file arrives compressed, so do could not inspect what this
		// step extracted. Apply the same withhold-everything rule to it.
		if echoesCredential(result.Body, credential.Key) || finishErr != nil && echoesCredential(finishErr.Error(), credential.Key) {
			return nil, errCredentialResponse
		}
		return result, finishErr
	}
	if providerErr := externalProviderError(contract, operation, result); providerErr != "" {
		return result, fmt.Errorf("%w: %s", ErrExternalProvider, providerErr)
	}
	return result, nil
}

func buildSafetyKoreaRequest(ctx context.Context, contract *ExternalContract, operation string, params map[string]string, credential ExternalCredential) (*http.Request, error) {
	if contract.Auth.Placement != "header" || contract.Auth.Name != "AuthKey" ||
		contract.Auth.CredentialScope != "https://www.safetykorea.kr/openapi/api/" {
		return nil, fmt.Errorf("SafetyKorea credential contract가 현재 구현과 일치하지 않습니다")
	}
	spec, ok := safetyKoreaOperationFor(operation)
	if !ok {
		return nil, fmt.Errorf("SafetyKorea operation %q은 지원하지 않습니다", operation)
	}
	required := make([]string, 0, len(spec.operation.Params))
	for _, param := range spec.operation.Params {
		if isRequired(param.Required) {
			required = append(required, param.Name)
		}
	}
	if len(params) != len(required) {
		return nil, fmt.Errorf("%s 요청변수는 %s만 허용합니다", operation, strings.Join(required, ", "))
	}
	for _, name := range required {
		if err := validateExternalParam(name, params[name]); err != nil {
			return nil, err
		}
	}
	if len(spec.keyOptions) > 0 && !spec.keyOptions[params["conditionKey"]] {
		return nil, fmt.Errorf("%s conditionKey %q은 공식 enum에 없습니다", operation, params["conditionKey"])
	}
	u := &url.URL{Scheme: "https", Host: "www.safetykorea.kr", Path: spec.path}
	q := u.Query()
	for _, name := range required {
		q.Set(name, params[name])
	}
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("AuthKey", credential.Key)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", fetch.DefaultUserAgent)
	return req, nil
}

func buildVWorldRequest(ctx context.Context, contract *ExternalContract, operation string, params map[string]string, credential ExternalCredential) (*http.Request, error) {
	if contract.Auth.Placement != "query" || contract.Auth.Name != "key" ||
		contract.Auth.CredentialScope != "https://api.vworld.kr/req/" {
		return nil, fmt.Errorf("VWorld credential contract가 현재 구현과 일치하지 않습니다")
	}
	if err := validateExternalParam("VWorld key", credential.Key); err != nil {
		return nil, err
	}
	if credential.Domain != "" {
		domain, err := url.Parse(credential.Domain)
		if err != nil || (domain.Scheme != "https" && domain.Scheme != "http") || domain.Hostname() == "" || domain.User != nil || domain.Fragment != "" {
			return nil, fmt.Errorf("VWorld 등록 domain이 유효한 HTTP(S) URL이 아닙니다")
		}
	}
	spec, ok := vWorldOperationFor(contract.ProviderFamily, operation)
	if !ok {
		if len(vWorldOperationRegistry[contract.ProviderFamily]) == 0 {
			return nil, fmt.Errorf("VWorld family %q은 자동 호출 대상이 아닙니다", contract.ProviderFamily)
		}
		return nil, fmt.Errorf("VWorld %s operation %q은 지원하지 않습니다", contract.ProviderFamily, operation)
	}
	allowed := make(map[string]bool, len(spec.operation.Params))
	required := make([]string, 0, len(spec.operation.Params))
	for _, param := range spec.operation.Params {
		allowed[param.Name] = true
		if isRequired(param.Required) {
			required = append(required, param.Name)
		}
	}
	if contract.ProviderFamily == "data" && operation == "GetFeature" &&
		strings.TrimSpace(params["geomFilter"]) == "" && strings.TrimSpace(params["attrFilter"]) == "" {
		return nil, fmt.Errorf("VWorld GetFeature는 geomFilter 또는 attrFilter 중 하나가 필요합니다")
	}
	dataCode := ""
	if contract.ProviderFamily == "data" {
		var ok bool
		dataCode, ok = vWorldDataCodes[contract.ProviderServiceID]
		if !ok {
			return nil, fmt.Errorf("VWorld data service %q의 고정 data 식별자가 검증되지 않았습니다", contract.ProviderServiceID)
		}
	}
	if contract.ProviderFamily == "search" {
		typeValue := strings.ToLower(params["type"])
		if (typeValue == "address" || typeValue == "district") && strings.TrimSpace(params["category"]) == "" {
			return nil, fmt.Errorf("VWorld search type=%s에는 category가 필요합니다", typeValue)
		}
	}
	if contract.ProviderFamily != "data" && contract.ProviderFamily != "address" && contract.ProviderFamily != "search" && contract.ProviderFamily != "ogc" {
		return nil, fmt.Errorf("VWorld family %q은 자동 호출 대상이 아닙니다", contract.ProviderFamily)
	}
	for name, value := range params {
		if name == "key" || name == "domain" || name == "service" || name == "request" || name == "data" {
			return nil, fmt.Errorf("%s는 odeduck이 주입하므로 params에 넣지 마세요", name)
		}
		if !allowed[name] {
			return nil, fmt.Errorf("%s는 VWorld %s의 공식 요청변수가 아닙니다", name, operation)
		}
		if err := validateExternalParam(name, value); err != nil {
			return nil, err
		}
		if options := spec.enums[name]; len(options) > 0 && !options[value] && !options[strings.ToLower(value)] {
			return nil, fmt.Errorf("%s=%q은 공식 enum에 없습니다", name, value)
		}
	}
	for _, name := range required {
		if strings.TrimSpace(params[name]) == "" {
			return nil, fmt.Errorf("VWorld %s에는 %s가 필요합니다", operation, name)
		}
	}
	if err := validateBoundedPositive(params, "size", 1000); err != nil {
		return nil, err
	}
	if err := validateBoundedPositive(params, "page", 0); err != nil {
		return nil, err
	}
	if contract.ProviderFamily == "ogc" {
		if err := validateBoundedPositive(params, "width", 2048); err != nil {
			return nil, err
		}
		if err := validateBoundedPositive(params, "height", 2048); err != nil {
			return nil, err
		}
		if err := validateBoundedPositive(params, "feature_count", 1000); err != nil {
			return nil, err
		}
		if err := validateBoundedPositive(params, "count", 1000); err != nil {
			return nil, err
		}
		if err := validateBoundedPositive(params, "maxfeatures", 1000); err != nil {
			return nil, err
		}
		for _, name := range []string{"i", "j", "startindex"} {
			if err := validateBoundedNonNegative(params, name); err != nil {
				return nil, err
			}
		}
	}
	u := &url.URL{Scheme: "https", Host: "api.vworld.kr", Path: spec.path}
	q := u.Query()
	q.Set("service", spec.service)
	q.Set("request", spec.request)
	q.Set("key", credential.Key)
	if dataCode != "" {
		q.Set("data", dataCode)
	}
	if credential.Domain != "" {
		q.Set("domain", credential.Domain)
	}
	for name, value := range params {
		q.Set(name, value)
	}
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, redactURLConstructionError(err, credential.Key)
	}
	req.Header.Set("Accept", "application/json,application/xml,image/png")
	req.Header.Set("User-Agent", fetch.DefaultUserAgent)
	return req, nil
}

func vWorldOGCError(operation string, result *CallResult, root map[string]any, structured bool) string {
	if structured {
		response := root
		if wrapped, ok := root["response"].(map[string]any); ok {
			response = wrapped
		}
		if status, ok := response["status"]; ok {
			if strings.EqualFold(fmt.Sprint(status), "OK") {
				return ""
			}
			return fmt.Sprintf("status=%v error=%v", status, response["error"])
		}
	}
	if operation == "wms.GetMap" && result.BodyEncoding == "base64" && strings.HasPrefix(strings.ToLower(result.ContentType), "image/") {
		return ""
	}
	rootName := externalXMLRoot(result.rawBody)
	if strings.Contains(strings.ToLower(rootName), "exception") {
		return fmt.Sprintf("VWorld OGC %s", rootName)
	}
	wantRoots := map[string]map[string]bool{
		"wms.GetCapabilities": {"WMS_Capabilities": true, "WMT_MS_Capabilities": true},
		"wms.GetFeatureInfo":  {"FeatureInfoResponse": true, "FeatureCollection": true},
		"wfs.GetFeature":      {"FeatureCollection": true},
		"wfs.GetCapabilities": {"WFS_Capabilities": true},
	}
	if wantRoots[operation][rootName] {
		return ""
	}
	return fmt.Sprintf("VWorld OGC %s 성공 envelope를 확인할 수 없습니다", operation)
}

func externalXMLRoot(body []byte) string {
	decoder := xml.NewDecoder(strings.NewReader(string(body)))
	for {
		token, err := decoder.Token()
		if err != nil {
			return ""
		}
		if start, ok := token.(xml.StartElement); ok {
			return start.Name.Local
		}
	}
}

func externalProviderError(contract *ExternalContract, operation string, result *CallResult) string {
	if result == nil {
		return "provider 응답이 없습니다"
	}
	root, structured := result.Body.(map[string]any)
	switch contract.AdapterID {
	case "safetykorea":
		if !structured {
			return "SafetyKorea 성공 envelope를 확인할 수 없습니다"
		}
		code, exists := root["resultCode"]
		if !exists {
			return "SafetyKorea resultCode가 없습니다"
		}
		if fmt.Sprint(code) == "2000" {
			return ""
		}
		return fmt.Sprintf("resultCode=%v resultMsg=%v", code, root["resultMsg"])
	case "vworld":
		if contract.ProviderFamily == "ogc" {
			return vWorldOGCError(operation, result, root, structured)
		}
		if !structured {
			return "VWorld 성공 envelope를 확인할 수 없습니다"
		}
		response := root
		if wrapped, ok := root["response"].(map[string]any); ok {
			response = wrapped
		}
		status, exists := response["status"]
		if !exists {
			return "VWorld response.status가 없습니다"
		}
		if strings.EqualFold(fmt.Sprint(status), "OK") {
			return ""
		}
		return fmt.Sprintf("status=%v error=%v", status, response["error"])
	}
	return "알 수 없는 provider adapter 응답입니다"
}

func redactURLConstructionError(err error, secret string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("external request URL 생성 실패: %s", redactSecret(err.Error(), secret))
}
