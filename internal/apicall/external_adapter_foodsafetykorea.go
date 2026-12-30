package apicall

import (
	"bytes"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// foodSafetyKorea demonstrates a service-specific detail link whose API
// key and service identifier are path segments in the eventual request URL.
var foodSafetyKorea = externalProvider{
	ExternalProviderAdapterInfo: ExternalProviderAdapterInfo{
		ID: "foodsafetykorea", Revision: 2, Provider: "FoodSafetyKorea",
		Canaries: []ExternalProviderAdapterCanary{
			{Variant: "service-detail", PK: "15058359", URL: "https://www.foodsafetykorea.go.kr/api/openApiInfo.do?menu_grp=MENU_GRP31&menu_no=656&show_cnt=10&start_idx=1&svc_no=I-0040&svc_type_cd=API_TYPE06"},
		},
	},
	auth:           ExternalAuthContract{Type: "api_key", Placement: "path", Name: "keyId", CredentialScope: "https://openapi.foodsafetykorea.go.kr/api/"},
	keyListedFirst: true,
	contractFor:    foodSafetyKoreaContract,
	request:        foodSafetyKoreaRequest,
	readAnswer:     foodSafetyKoreaAnswer,
}

const foodSafetyKoreaListOperation = "list"

var foodSafetyKoreaBaseParams = []Param{
	{Name: "dataType", Required: "필수", Desc: "json|xml"},
	{Name: "startIdx", Required: "필수", Desc: "1 이상의 시작 위치"},
	{Name: "endIdx", Required: "필수", Desc: "종료 위치; 한 요청 최대 1,000건"},
}

var foodSafetyKoreaServiceID = regexp.MustCompile(`^[A-Za-z0-9-]+$`)
var foodSafetyKoreaKey = regexp.MustCompile(`^[A-Za-z0-9_-]{8,256}$`)
var foodSafetyKoreaParameterName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,127}$`)

var foodSafetyKoreaDetailQuery = map[string]bool{
	"menu_grp":    true,
	"menu_no":     true,
	"show_cnt":    true,
	"start_idx":   true,
	"svc_no":      true,
	"svc_type_cd": true,
}

func foodSafetyKoreaContract(target *url.URL) (*ExternalContract, bool) {
	host, path, ok := providerURLShape(target)
	if !ok || host != "www.foodsafetykorea.go.kr" ||
		path != "/api/openApiInfo.do" {
		return nil, false
	}
	query, ok := providerQuery(target, []string{"svc_no"}, foodSafetyKoreaDetailQuery)
	if !ok || !foodSafetyKoreaServiceID.MatchString(query.Get("svc_no")) {
		return nil, false
	}
	documentationTarget := *target
	documentationTarget.Scheme = "https"
	documentationTarget.Host = "www.foodsafetykorea.go.kr"
	return &ExternalContract{
		ProviderFamily:    "dataset",
		ProviderServiceID: query.Get("svc_no"),
		DocumentationURL:  documentationTarget.String(),
		ApplicationURL:    "https://www.foodsafetykorea.go.kr/api/newUserApiKey.do?menu_grp=MENU_GRP32&menu_no=691",
		AccessMode:        "provider_account_required",
		InvocationState:   InvocationImplemented,
		Operations: []ExternalOperation{{
			Name: foodSafetyKoreaListOperation, Description: "서비스별 식품안전 데이터 목록", ResponseKind: "json_or_xml", DynamicParams: true,
			Params: append([]Param(nil), foodSafetyKoreaBaseParams...),
		}},
		VerifiedAt: "2026-09-01",
	}, true
}

func foodSafetyKoreaRequest(call externalCall) (*externalRequest, error) {
	contract, operation, params := call.contract, call.operation, call.params
	schema, err := foodSafetyKoreaSchema(call)
	if err != nil {
		return nil, err
	}
	if !foodSafetyKoreaServiceID.MatchString(contract.ProviderServiceID) {
		return nil, fmt.Errorf("FoodSafetyKorea credential/service contract가 현재 구현과 일치하지 않습니다")
	}
	if operation != foodSafetyKoreaListOperation {
		return nil, fmt.Errorf("FoodSafetyKorea operation %q은 지원하지 않습니다 (list만 지원)", operation)
	}
	if !call.keyMatches(foodSafetyKoreaKey) {
		return nil, fmt.Errorf("FoodSafetyKorea key는 8~256자의 영문·숫자·_- 형식이어야 합니다")
	}
	dataType := strings.ToLower(params["dataType"])
	if dataType != "json" && dataType != "xml" {
		return nil, fmt.Errorf("dataType은 json 또는 xml이어야 합니다")
	}
	start, startErr := strconv.Atoi(params["startIdx"])
	end, endErr := strconv.Atoi(params["endIdx"])
	if startErr != nil || endErr != nil || start < 1 || end < start || end-start+1 > 1000 {
		return nil, fmt.Errorf("startIdx/endIdx는 1 이상이며 한 요청 범위가 1,000건 이하여야 합니다")
	}
	for _, param := range foodSafetyKoreaBaseParams {
		if _, ok := schema[param.Name]; !ok {
			return nil, fmt.Errorf("FoodSafetyKorea 공식 요청인자 표에서 %s를 확인하지 못했습니다", param.Name)
		}
	}
	filterNames := make([]string, 0, len(params)-3)
	for name, value := range params {
		if name == "dataType" || name == "startIdx" || name == "endIdx" {
			continue
		}
		if name == "keyId" || name == "serviceId" {
			return nil, fmt.Errorf("%s는 odeduck이 주입하므로 params에 넣지 마세요", name)
		}
		if _, ok := schema[name]; !ok {
			return nil, fmt.Errorf("%s는 공식 요청인자 표에 없는 filter입니다", name)
		}
		if err := validateExternalParam(name, value); err != nil {
			return nil, err
		}
		filterNames = append(filterNames, name)
	}
	sort.Strings(filterNames)
	path := contract.ProviderServiceID + "/" + dataType + "/" + strconv.Itoa(start) + "/" + strconv.Itoa(end)
	if len(filterNames) > 0 {
		filters := make([]string, 0, len(filterNames))
		for _, name := range filterNames {
			filters = append(filters, name+"="+strings.ReplaceAll(url.QueryEscape(params[name]), "+", "%20"))
		}
		path += "/" + strings.Join(filters, "&")
	}
	return &externalRequest{path: path, accept: "application/json,application/xml"}, nil
}

// foodSafetyKoreaSchema reads the request table of one service, the only
// official source for its filters.
func foodSafetyKoreaSchema(call externalCall) (map[string]Param, error) {
	contract := call.contract
	u, err := url.Parse(contract.DocumentationURL)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || !strings.EqualFold(u.Host, "www.foodsafetykorea.go.kr") ||
		u.Path != "/api/openApiInfo.do" || u.Query().Get("svc_no") != contract.ProviderServiceID || u.User != nil || u.Fragment != "" {
		return nil, fmt.Errorf("FoodSafetyKorea documentation URL이 검증된 service detail 형식이 아닙니다")
	}
	return call.inspect(func(page []byte) (map[string]Param, error) {
		doc, err := goquery.NewDocumentFromReader(bytes.NewReader(page))
		if err != nil {
			return nil, err
		}
		if serviceID, ok := doc.Find("#svc_no").First().Attr("value"); !ok || strings.TrimSpace(serviceID) != contract.ProviderServiceID {
			return nil, fmt.Errorf("FoodSafetyKorea detail page의 service ID가 일치하지 않습니다")
		}
		var schema map[string]Param
		doc.Find("table").EachWithBreak(func(_ int, table *goquery.Selection) bool {
			if cleanText(table.Find("caption").First().Text()) != "요청인자" {
				return true
			}
			candidate := map[string]Param{}
			table.Find("tbody tr").Each(func(_ int, row *goquery.Selection) {
				cells := row.Find("td")
				if cells.Length() < 4 {
					return
				}
				name := cleanText(cells.Eq(1).Text())
				if !foodSafetyKoreaParameterName.MatchString(name) {
					return
				}
				typeText := cleanText(cells.Eq(2).Text())
				candidate[name] = Param{Name: name, Required: map[bool]string{true: "필수", false: "선택"}[strings.Contains(typeText, "필수")], Desc: cleanText(cells.Eq(3).Text())}
			})
			if candidate["keyId"].Name != "" && candidate["serviceId"].Name != "" &&
				candidate["dataType"].Name != "" && candidate["startIdx"].Name != "" && candidate["endIdx"].Name != "" {
				schema = candidate
				return false
			}
			return true
		})
		if len(schema) == 0 {
			return nil, fmt.Errorf("FoodSafetyKorea 공식 페이지에서 요청인자 표를 찾지 못했습니다")
		}
		return schema, nil
	})
}

func foodSafetyKoreaAnswer(call externalCall, result *CallResult) error {
	service, structured := result.Body.(map[string]any)
	if !structured {
		return fmt.Errorf("FoodSafetyKorea 성공 envelope를 확인할 수 없습니다")
	}
	if wrapped, ok := service[call.contract.ProviderServiceID].(map[string]any); ok {
		service = wrapped
	}
	outcome, _ := service["RESULT"].(map[string]any)
	code, exists := outcome["CODE"]
	if !exists {
		return fmt.Errorf("FoodSafetyKorea RESULT.CODE가 없습니다")
	}
	if fmt.Sprint(code) != "INFO-000" {
		return fmt.Errorf("CODE=%v MSG=%v", code, outcome["MSG"])
	}
	return nil
}
