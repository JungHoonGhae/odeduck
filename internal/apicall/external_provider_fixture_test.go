package apicall

import (
	"fmt"
	"net/url"
	"slices"
	"testing"
	"time"
)

// 실제 기관이라면 이 변수와 함수들이 external_adapter_<기관>.go 한 파일의 전부다.
var fixtureAgency = externalProvider{
	ExternalProviderAdapterInfo: ExternalProviderAdapterInfo{
		ID: "fixture-agency", Revision: 1, Provider: "Fixture Agency",
		Canaries: []ExternalProviderAdapterCanary{{Variant: "guide", PK: "99999999", URL: "https://www.agency.example/guide"}},
	},
	auth:        ExternalAuthContract{Type: "api_key", Placement: "query", Name: "agency_pass", CredentialScope: "https://api.agency.example/v1/"},
	contractFor: fixtureAgencyContract,
	request:     fixtureAgencyRequest,
	readAnswer:  fixtureAgencyAnswer,
}

var fixtureAgencyOperations = []externalOperation{{path: "items.json", operation: ExternalOperation{
	Name: "items", Description: "가짜 목록", ResponseKind: "json", Params: []Param{{Name: "name", Required: "필수"}},
}}}

func fixtureAgencyContract(target *url.URL) (*ExternalContract, bool) {
	host, path, ok := providerURLShape(target)
	if !ok || !isHTTPS(target) || target.RawQuery != "" || host != "www.agency.example" || path != "/guide" {
		return nil, false
	}
	return &ExternalContract{
		ProviderFamily: "fixture", DocumentationURL: "https://www.agency.example/guide", ApplicationURL: "https://www.agency.example/apply",
		AccessMode: "provider_account_required", InvocationState: InvocationImplemented,
		Operations: publicOperations(fixtureAgencyOperations), VerifiedAt: time.Now().UTC().Format("2006-01-02"),
	}, true
}

func fixtureAgencyRequest(call externalCall) (*externalRequest, error) {
	spec, ok := findOperation(fixtureAgencyOperations, call.operation)
	if !ok || len(call.params) != 1 {
		return nil, fmt.Errorf("Fixture Agency 요청이 맞지 않습니다")
	}
	if err := validateExternalParam("name", call.params["name"]); err != nil {
		return nil, err
	}
	return &externalRequest{path: spec.path, query: url.Values{"name": {call.params["name"]}}, accept: "application/json"}, nil
}

func fixtureAgencyAnswer(_ externalCall, result *CallResult) error {
	if root, _ := result.Body.(map[string]any); root["ok"] != true {
		return fmt.Errorf("Fixture Agency 오류")
	}
	return nil
}

// UseFixtureAgency는 등록 한 곳, externalProviders에 한 항목을 더하는 일만 한다.
func UseFixtureAgency(t *testing.T) {
	useProviders(t, append(slices.Clone(externalProviders), fixtureAgency)...)
}

// UseOnlyFixtureAgency는 다른 기관의 확인 날짜와 무관하게 doctor를 점검하게 한다.
func UseOnlyFixtureAgency(t *testing.T) { useProviders(t, fixtureAgency) }

func useProviders(t *testing.T, providers ...externalProvider) {
	t.Helper()
	before := externalProviders
	externalProviders = providers
	t.Cleanup(func() { externalProviders = before })
}
