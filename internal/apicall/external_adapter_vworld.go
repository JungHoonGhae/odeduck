package apicall

import (
	"encoding/xml"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// vWorld demonstrates a provider with several versioned guide families.
// The catalogue still publishes both HTTP and HTTPS detail links, so matching a
// legacy HTTP link is allowed; returned documentation/application addresses are
// fixed HTTPS URLs and the untrusted target itself is never fetched here.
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
	contractFor:  vWorldContract,
	request:      vWorldRequest,
	readAnswer:   vWorldAnswer,
}

var vWorldServiceID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
var vWorldAPINumber = regexp.MustCompile(`^[0-9]+$`)

// vWorldDataCodes binds each reviewed data-guide service ID to the fixed data
// identifier published on that exact guide. Unknown service IDs remain
// discoverable contracts but are not callable until this evidence is added.
var vWorldDataCodes = map[string]string{
	"cadastral": "LP_PA_CBND_BUBUN",
	"adsigg":    "LT_C_ADSIGG_INFO",
	"utiscctv":  "LT_P_UTISCCTV",
	"lhblpn":    "LT_C_LHBLPN",
	"ademd":     "LT_C_ADEMD_INFO",
	"adsido":    "LT_C_ADSIDO_INFO",
	"upisuq151": "LT_C_UPISUQ151",
	"sgisgolf":  "LT_P_SGISGOLF",
	"spbd":      "LT_C_SPBD",
}

var vWorldStaticGuidePaths = map[string]bool{
	"/dev/v4dv_geocoderguide2_s001.do":   true,
	"/dev/v4dv_opn2dmap2guide_s001.do":   true,
	"/dev/v4dv_opnws3dmap3guide_s001.do": true,
	"/dev/v4dv_search2_s001.do":          true,
	"/dev/v4dv_static2_s001.do":          true,
	"/dev/v4dv_wmsguide2_s001.do":        true,
	"/dev/v4dv_wmtsguide_s001.do":        true,
}

var vWorldGuideVersions = map[string]string{
	"/dev/v4dv_2ddataguide2_s002.do":     "2.0",
	"/dev/v4dv_geocoderguide2_s001.do":   "2.0",
	"/dev/v4dv_opn2dmap2guide_s001.do":   "2.0",
	"/dev/v4dv_opnws3dmap3guide_s001.do": "3.0",
	"/dev/v4dv_search2_s001.do":          "2.0",
	"/dev/v4dv_static2_s001.do":          "2.0",
	"/dev/v4dv_wmsguide2_s001.do":        "2.0",
}

func vWorldContract(target *url.URL) (*ExternalContract, bool) {
	host, path, ok := providerURLShape(target)
	if !ok || host != "www.vworld.kr" {
		return nil, false
	}

	serviceID := ""
	family := ""
	switch path {
	case "/dev/v4dv_2ddataguide2_s002.do":
		query, valid := providerQuery(target, []string{"svcIde"}, map[string]bool{"svcIde": true})
		if !valid || !vWorldServiceID.MatchString(query.Get("svcIde")) {
			return nil, false
		}
		serviceID = query.Get("svcIde")
		family = "data"
	case "/dtna/dtna_apiSvcList_s001.do":
		if _, valid := providerQuery(target, []string{"searchKeyword"}, map[string]bool{"searchKeyword": true}); !valid {
			return nil, false
		}
		family = "catalog"
	case "/dtna/dtna_apiSvcFc_s001.do":
		query, valid := providerQuery(target, []string{"apiNum"}, map[string]bool{"apiNum": true})
		if !valid || !vWorldAPINumber.MatchString(query.Get("apiNum")) {
			return nil, false
		}
		serviceID = query.Get("apiNum")
		family = "catalog"
	default:
		if !vWorldStaticGuidePaths[path] || target.RawQuery != "" {
			return nil, false
		}
		switch path {
		case "/dev/v4dv_geocoderguide2_s001.do":
			family = "address"
		case "/dev/v4dv_search2_s001.do":
			family = "search"
		case "/dev/v4dv_wmsguide2_s001.do":
			family = "ogc"
		default:
			family = "unimplemented"
		}
	}
	state := InvocationImplemented
	operations := publicOperations(vWorldFamilies[family])
	if family == "data" && vWorldDataCodes[serviceID] == "" {
		operations = nil
	}
	if len(operations) == 0 {
		state = InvocationNotImplemented
	}

	return &ExternalContract{
		ProviderFamily:       family,
		ProviderServiceID:    serviceID,
		DocumentationURL:     "https://www.vworld.kr/dev/v4apiRefer.do",
		DocumentationVersion: vWorldGuideVersions[path],
		ApplicationURL:       "https://www.vworld.kr/mypo/mypo_apiKey_i001.do",
		AccessMode:           "provider_account_required",
		InvocationState:      state,
		Operations:           operations,
		VerifiedAt:           "2026-09-01",
	}, true
}

var vWorldFamilies = map[string][]externalOperation{
	"data": {
		vWorldDataOperation("GetFeature", "2D 데이터 객체 조회"),
	},
	"address": {{
		operation: ExternalOperation{Name: "GetCoord", Description: "주소를 좌표로 변환", ResponseKind: "json_or_xml", Params: []Param{
			{Name: "format", Required: "선택", Desc: "json|xml"}, {Name: "errorFormat", Required: "선택", Desc: "json|xml"},
			{Name: "type", Required: "필수", Desc: "road|parcel"}, {Name: "address", Required: "필수", Desc: "검색 주소"},
			{Name: "refine", Required: "선택", Desc: "true|false"}, {Name: "simple", Required: "선택", Desc: "true|false"},
			{Name: "crs", Required: "선택", Desc: "기본 EPSG:4326"},
		}},
		path: "address", fixed: map[string]string{"service": "address", "request": "GetCoord"},
		enums: map[string]map[string]bool{
			"format": stringSet("json", "xml"), "errorFormat": stringSet("json", "xml"),
			"type": stringSet("road", "parcel"), "refine": stringSet("true", "false"), "simple": stringSet("true", "false"),
		},
	}},
	"search": {{
		operation: ExternalOperation{Name: "Search", Description: "장소·주소·행정구역·도로 검색", ResponseKind: "json_or_xml", Params: []Param{
			{Name: "format", Required: "선택", Desc: "json|xml"}, {Name: "errorFormat", Required: "선택", Desc: "json|xml"},
			{Name: "size", Required: "선택", Desc: "1~1000"}, {Name: "page", Required: "선택", Desc: "1 이상"},
			{Name: "query", Required: "필수", Desc: "검색어"}, {Name: "type", Required: "필수", Desc: "place|address|district|road"},
			{Name: "category", Required: "조건부", Desc: "address·district에는 필수"}, {Name: "bbox", Required: "선택"},
			{Name: "crs", Required: "선택"},
		}},
		path: "search", fixed: map[string]string{"service": "search", "request": "search"},
		enums: map[string]map[string]bool{
			"format": stringSet("json", "xml"), "errorFormat": stringSet("json", "xml"),
			"type": stringSet("place", "address", "district", "road"),
		},
	}},
	"ogc": {
		{
			operation: ExternalOperation{Name: "wms.GetMap", Description: "WMS 지도 이미지", ResponseKind: "image", Params: []Param{
				{Name: "version", Required: "선택"}, {Name: "format", Required: "선택"}, {Name: "exceptions", Required: "선택"},
				{Name: "layers", Required: "필수"}, {Name: "styles", Required: "선택"}, {Name: "bbox", Required: "필수"},
				{Name: "width", Required: "필수", Desc: "1~2048"}, {Name: "height", Required: "필수", Desc: "1~2048"},
				{Name: "transparent", Required: "선택", Desc: "true|false"}, {Name: "bgcolor", Required: "선택"}, {Name: "crs", Required: "선택"},
			}},
			path: "wms", fixed: map[string]string{"service": "WMS", "request": "GetMap"},
			enums: map[string]map[string]bool{"transparent": stringSet("TRUE", "FALSE", "true", "false")},
		},
		{
			operation: ExternalOperation{Name: "wms.GetCapabilities", Description: "WMS capability 문서", ResponseKind: "xml", Params: []Param{
				{Name: "version", Required: "선택"}, {Name: "format", Required: "선택"}, {Name: "exceptions", Required: "선택"},
			}},
			path: "wms", fixed: map[string]string{"service": "WMS", "request": "GetCapabilities"},
		},
		{
			operation: ExternalOperation{Name: "wms.GetFeatureInfo", Description: "WMS 화면 좌표의 feature 정보", ResponseKind: "json_or_xml", Params: []Param{
				{Name: "version", Required: "선택"}, {Name: "layers", Required: "필수"}, {Name: "styles", Required: "선택"},
				{Name: "crs", Required: "선택"}, {Name: "bbox", Required: "필수"}, {Name: "width", Required: "필수"},
				{Name: "height", Required: "필수"}, {Name: "query_layers", Required: "필수"}, {Name: "info_format", Required: "선택"},
				{Name: "feature_count", Required: "선택", Desc: "1~1000"}, {Name: "i", Required: "필수", Desc: "0 이상"},
				{Name: "j", Required: "필수", Desc: "0 이상"}, {Name: "exceptions", Required: "선택"},
			}},
			path: "wms", fixed: map[string]string{"service": "WMS", "request": "GetFeatureInfo"},
		},
		{
			operation: ExternalOperation{Name: "wfs.GetFeature", Description: "WFS feature 조회", ResponseKind: "xml", Params: []Param{
				{Name: "version", Required: "선택"}, {Name: "output", Required: "선택"}, {Name: "format_options", Required: "선택"},
				{Name: "exceptions", Required: "선택"}, {Name: "typename", Required: "필수"}, {Name: "featureid", Required: "선택"},
				{Name: "bbox", Required: "선택"}, {Name: "propertyname", Required: "선택"}, {Name: "maxfeatures", Required: "선택", Desc: "1~1000"},
				{Name: "count", Required: "선택", Desc: "1~1000"}, {Name: "startindex", Required: "선택", Desc: "0 이상"},
				{Name: "sortby", Required: "선택"}, {Name: "srsname", Required: "선택"}, {Name: "filter", Required: "선택"},
			}},
			path: "wfs", fixed: map[string]string{"service": "WFS", "request": "GetFeature"},
		},
		{
			operation: ExternalOperation{Name: "wfs.GetCapabilities", Description: "WFS capability 문서", ResponseKind: "xml", Params: []Param{
				{Name: "version", Required: "선택"}, {Name: "output", Required: "선택"}, {Name: "exceptions", Required: "선택"},
			}},
			path: "wfs", fixed: map[string]string{"service": "WFS", "request": "GetCapabilities"},
		},
	},
}

func vWorldDataOperation(name, description string) externalOperation {
	return externalOperation{
		operation: ExternalOperation{Name: name, Description: description, ResponseKind: "json_or_xml", Params: []Param{
			{Name: "format", Required: "선택", Desc: "json|xml"}, {Name: "errorFormat", Required: "선택", Desc: "json|xml"},
			{Name: "size", Required: "선택", Desc: "1~1000"}, {Name: "page", Required: "선택", Desc: "1 이상"},
			{Name: "geomFilter", Required: "조건부", Desc: "POINT|LINESTRING|POLYGON|MULTIPOLYGON|BOX"},
			{Name: "attrFilter", Required: "조건부", Desc: "속성명:연산자:비교값"}, {Name: "columns", Required: "선택"},
			{Name: "geometry", Required: "선택"}, {Name: "attribute", Required: "선택"}, {Name: "buffer", Required: "선택"},
			{Name: "crs", Required: "선택"},
		}},
		path: "data", fixed: map[string]string{"service": "data", "request": name},
		enums: map[string]map[string]bool{"format": stringSet("json", "xml"), "errorFormat": stringSet("json", "xml")},
	}
}

func vWorldRequest(call externalCall) (*externalRequest, error) {
	contract, operation, params := call.contract, call.operation, call.params
	if call.domain != "" {
		domain, err := url.Parse(call.domain)
		if err != nil || (domain.Scheme != "https" && domain.Scheme != "http") || domain.Hostname() == "" || domain.User != nil || domain.Fragment != "" {
			return nil, fmt.Errorf("VWorld 등록 domain이 유효한 HTTP(S) URL이 아닙니다")
		}
	}
	spec, ok := findOperation(vWorldFamilies[contract.ProviderFamily], operation)
	if !ok {
		if len(vWorldFamilies[contract.ProviderFamily]) == 0 {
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
	query := url.Values{}
	for name, value := range spec.fixed {
		query.Set(name, value)
	}
	if dataCode != "" {
		query.Set("data", dataCode)
	}
	if call.domain != "" {
		query.Set("domain", call.domain)
	}
	for name, value := range params {
		query.Set(name, value)
	}
	return &externalRequest{path: spec.path, query: query, accept: "application/json,application/xml,image/png"}, nil
}

func vWorldAnswer(call externalCall, result *CallResult) error {
	response, structured := result.Body.(map[string]any)
	if wrapped, ok := response["response"].(map[string]any); ok {
		response = wrapped
	}
	status, exists := response["status"]
	switch {
	case exists && strings.EqualFold(fmt.Sprint(status), "OK"):
		return nil
	case exists:
		return fmt.Errorf("status=%v error=%v", status, response["error"])
	case call.contract.ProviderFamily == "ogc":
		return vWorldOGCError(call.operation, result)
	case !structured:
		return fmt.Errorf("VWorld 성공 envelope를 확인할 수 없습니다")
	}
	return fmt.Errorf("VWorld response.status가 없습니다")
}

func vWorldOGCError(operation string, result *CallResult) error {
	if operation == "wms.GetMap" && result.BodyEncoding == "base64" && strings.HasPrefix(strings.ToLower(result.ContentType), "image/") {
		return nil
	}
	rootName := vWorldXMLRoot(result.rawBody)
	if strings.Contains(strings.ToLower(rootName), "exception") {
		return fmt.Errorf("VWorld OGC %s", rootName)
	}
	wantRoots := map[string]map[string]bool{
		"wms.GetCapabilities": {"WMS_Capabilities": true, "WMT_MS_Capabilities": true},
		"wms.GetFeatureInfo":  {"FeatureInfoResponse": true, "FeatureCollection": true},
		"wfs.GetFeature":      {"FeatureCollection": true},
		"wfs.GetCapabilities": {"WFS_Capabilities": true},
	}
	if wantRoots[operation][rootName] {
		return nil
	}
	return fmt.Errorf("VWorld OGC %s 성공 envelope를 확인할 수 없습니다", operation)
}

func vWorldXMLRoot(body []byte) string {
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
