// Providers not yet moved to an externalProvider module. Removed with the last one.
package apicall

import (
	"context"
	"fmt"
	"net/http"
)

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

func (c *ExternalCaller) callLegacy(ctx context.Context, contract *ExternalContract, operation string, params map[string]string, credential ExternalCredential) (*CallResult, error) {
	var req *http.Request
	var err error
	switch contract.AdapterID {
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
	return result, nil
}

func redactURLConstructionError(err error, secret string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("external request URL 생성 실패: %s", redactSecret(err.Error(), secret))
}
