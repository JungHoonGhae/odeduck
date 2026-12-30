package apicall

import (
	"fmt"
	"net/url"
	"strings"
)

// safetyKorea is the strictest reference shape: one HTTPS hub path, no query
// parameters, and a provider-scoped header credential.
var safetyKorea = externalProvider{
	ExternalProviderAdapterInfo: ExternalProviderAdapterInfo{
		ID: "safetykorea", Revision: 2, Provider: "SafetyKorea",
		Canaries: []ExternalProviderAdapterCanary{
			{Variant: "openapi-hub", PK: "15116894", URL: "https://www.safetykorea.kr/release/openapi"},
		},
	},
	auth:           ExternalAuthContract{Type: "api_key", Placement: "header", Name: "AuthKey", CredentialScope: "https://www.safetykorea.kr/openapi/api/"},
	keyListedFirst: true,
	contractFor:    safetyKoreaContract,
	request:        safetyKoreaRequest,
	readAnswer:     safetyKoreaAnswer,
}

var safetyKoreaOperations = []externalOperation{
	{
		operation: ExternalOperation{Name: "certificationList", Description: "KC 인증정보 검색", ResponseKind: "json", Params: []Param{
			{Name: "conditionKey", Required: "필수", Desc: "all|certNum|productName|modelName|certDate|signDate"},
			{Name: "conditionValue", Required: "필수", Desc: "검색어"},
		}},
		path:  "cert/certificationList.json",
		enums: map[string]map[string]bool{"conditionKey": stringSet("all", "certNum", "productName", "modelName", "certDate", "signDate")},
	},
	{
		operation: ExternalOperation{Name: "certificationDetail", Description: "KC 인증정보 상세", ResponseKind: "json", Params: []Param{
			{Name: "certNum", Required: "필수", Desc: "인증번호"},
		}},
		path: "cert/certificationDetail.json",
	},
	{
		operation: ExternalOperation{Name: "recallList", Description: "국내 리콜정보 검색", ResponseKind: "json", Params: []Param{
			{Name: "conditionKey", Required: "필수", Desc: "all|barcodeNum|recallProductName|recallBrandName|recallModelName|certNum|publishDate"},
			{Name: "conditionValue", Required: "필수", Desc: "검색어"},
		}},
		path:  "recall/recallList.json",
		enums: map[string]map[string]bool{"conditionKey": stringSet("all", "barcodeNum", "recallProductName", "recallBrandName", "recallModelName", "certNum", "publishDate")},
	},
	{
		operation: ExternalOperation{Name: "recallDetail", Description: "국내 리콜정보 상세", ResponseKind: "json", Params: []Param{
			{Name: "recallUid", Required: "필수", Desc: "리콜 아이디"},
		}},
		path: "recall/recallDetail.json",
	},
	{
		operation: ExternalOperation{Name: "fRecallList", Description: "국외 리콜정보 검색", ResponseKind: "json", Params: []Param{
			{Name: "conditionKey", Required: "필수", Desc: "all|recallProductName|recallBrandName|recallModelName|publishDate|fRecallUid"},
			{Name: "conditionValue", Required: "필수", Desc: "검색어"},
		}},
		path:  "recall/fRecallList.json",
		enums: map[string]map[string]bool{"conditionKey": stringSet("all", "recallProductName", "recallBrandName", "recallModelName", "publishDate", "fRecallUid")},
	},
}

func safetyKoreaContract(target *url.URL) (*ExternalContract, bool) {
	host, path, ok := providerURLShape(target)
	if !ok || !isHTTPS(target) || target.RawQuery != "" ||
		host != "www.safetykorea.kr" ||
		path != "/release/openapi" {
		return nil, false
	}
	return &ExternalContract{
		ProviderFamily:       "product-safety",
		DocumentationURL:     "https://www.safetykorea.kr/resources/fileData/openapi/Open_API_%EC%82%AC%EC%9A%A9%EC%84%A4%EB%AA%85%EC%84%9C_v2.0.pdf",
		DocumentationVersion: "2.0 (2025-06-30)",
		ApplicationURL:       "https://www.safetykorea.kr/release/openapi2",
		AccessMode:           "manual_approval",
		InvocationState:      InvocationImplemented,
		Operations:           publicOperations(safetyKoreaOperations),
		VerifiedAt:           "2026-09-01",
	}, true
}

func safetyKoreaRequest(call externalCall) (*externalRequest, error) {
	operation, params := call.operation, call.params
	spec, ok := findOperation(safetyKoreaOperations, operation)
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
	if options := spec.enums["conditionKey"]; options != nil && !options[params["conditionKey"]] {
		return nil, fmt.Errorf("%s conditionKey %q은 공식 enum에 없습니다", operation, params["conditionKey"])
	}
	query := url.Values{}
	for _, name := range required {
		query.Set(name, params[name])
	}
	return &externalRequest{path: spec.path, query: query, accept: "application/json"}, nil
}

func safetyKoreaAnswer(_ externalCall, result *CallResult) error {
	root, structured := result.Body.(map[string]any)
	if !structured {
		return fmt.Errorf("SafetyKorea 성공 envelope를 확인할 수 없습니다")
	}
	code, exists := root["resultCode"]
	if !exists {
		return fmt.Errorf("SafetyKorea resultCode가 없습니다")
	}
	if fmt.Sprint(code) != "2000" {
		return fmt.Errorf("resultCode=%v resultMsg=%v", code, root["resultMsg"])
	}
	return nil
}
