package apicall

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"
)

// openDART covers the 공시정보 guides that data.go.kr already catalogues
// as LINK datasets. All three guides share one key and one identifier
// (corp_code), so any of their PKs exposes the same company-to-filing path.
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
	contractFor: openDARTContract,
	request:     openDARTRequest,
	readAnswer:  openDARTAnswer,
}

const (
	openDARTFindCompany = "findCompany"
	openDARTCompany     = "company"
	openDARTList        = "list"

	openDARTStatusOK     = "000"
	openDARTStatusNoData = "013"

	maxOpenDARTCandidates = 50
)

var openDARTOperations = []externalOperation{
	{path: "corpCode.xml", operation: ExternalOperation{
		Name:         openDARTFindCompany,
		Description:  "회사 이름으로 DART 고유번호(corp_code) 후보 찾기. 공식 고유번호 전체 파일을 내려받아 로컬에서 이름으로 고른다. 이름이 같은 회사가 여럿일 수 있으니 company의 사업자등록번호·법인등록번호·주소로 구분한다",
		ResponseKind: "json",
		Params:       []Param{{Name: "corp_name", Required: "필수", Desc: "회사 이름. 법인격 표기와 공백은 무시하고 비교하며 공식 요청변수가 아닌 로컬 조건이다"}},
	}},
	{path: "company.json", operation: ExternalOperation{
		Name:         openDARTCompany,
		Description:  "기업개황: 정식명칭·종목코드·법인등록번호·사업자등록번호·주소",
		ResponseKind: "json",
		Params:       []Param{{Name: "corp_code", Required: "필수", Desc: "고유번호 8자리"}},
	}},
	{path: "list.json", operation: ExternalOperation{
		Name:         openDARTList,
		Description:  "공시 목록. 결과의 sourceLinks가 접수번호별 공식 원문 주소다. report_nm의 [기재정정] 등과 rm의 정·철은 정정·철회 표시다",
		ResponseKind: "json",
		Params: []Param{
			{Name: "corp_code", Required: "필수", Desc: "고유번호 8자리. 공식 문서에서는 선택이지만 다른 회사 공시가 섞이지 않도록 필수로 받는다"},
			{Name: "bgn_de", Required: "필수", Desc: "검색 시작 접수일 YYYYMMDD. 생략하면 종료일 하루만 조회되므로 필수로 받는다"},
			{Name: "end_de", Required: "필수", Desc: "검색 종료 접수일 YYYYMMDD"},
			{Name: "last_reprt_at", Required: "선택", Desc: "Y는 최종보고서만, 기본 N은 정정 포함 전체"},
			{Name: "pblntf_ty", Required: "선택", Desc: "A 정기 B 주요사항 C 발행 D 지분 E 기타 F 외부감사 G 펀드 H 자산유동화 I 거래소 J 공정위"},
			{Name: "page_no", Required: "선택", Desc: "페이지 번호, 기본 1"},
			{Name: "page_count", Required: "선택", Desc: "페이지당 1~100건, 기본 10"},
		},
	}},
}

var (
	openDARTGuides   = map[string]bool{"2019001": true, "2019002": true, "2019018": true}
	openDARTQuery    = map[string]bool{"apiGrpCd": true, "apiId": true}
	openDARTPatterns = map[string]*regexp.Regexp{
		"corp_code":     regexp.MustCompile(`^[0-9]{8}$`),
		"bgn_de":        regexp.MustCompile(`^[0-9]{8}$`),
		"end_de":        regexp.MustCompile(`^[0-9]{8}$`),
		"last_reprt_at": regexp.MustCompile(`^[YN]$`),
		"pblntf_ty":     regexp.MustCompile(`^[A-J]$`),
	}
	openDARTKey       = regexp.MustCompile(`^[0-9A-Za-z]{40}$`)
	openDARTReceiptNo = regexp.MustCompile(`^[0-9]{14}$`)
	corporateForm     = strings.NewReplacer("주식회사", "", "(주)", "", "㈜", "", "유한회사", "", "(유)", "", " ", "")
)

func openDARTContract(target *url.URL) (*ExternalContract, bool) {
	host, path, ok := providerURLShape(target)
	if !ok || host != "opendart.fss.or.kr" || path != "/guide/detail.do" {
		return nil, false
	}
	query, ok := providerQuery(target, []string{"apiGrpCd", "apiId"}, openDARTQuery)
	if !ok || query.Get("apiGrpCd") != "DS001" || !openDARTGuides[query.Get("apiId")] {
		return nil, false
	}
	return &ExternalContract{
		ProviderFamily:    "disclosure",
		ProviderServiceID: query.Get("apiId"),
		DocumentationURL:  "https://opendart.fss.or.kr/guide/detail.do?apiGrpCd=DS001&apiId=" + query.Get("apiId"),
		ApplicationURL:    "https://opendart.fss.or.kr/uss/umt/EgovMberInsertView.do",
		AccessMode:        "provider_account_required",
		InvocationState:   InvocationImplemented,
		Operations:        publicOperations(openDARTOperations),
		VerifiedAt:        "2026-12-30",
	}, true
}

func openDARTRequest(call externalCall) (*externalRequest, error) {
	operation, params := call.operation, call.params
	if !call.keyMatches(openDARTKey) {
		return nil, fmt.Errorf("OpenDART key는 40자리 영문·숫자여야 합니다")
	}
	spec, ok := findOperation(openDARTOperations, operation)
	if !ok {
		return nil, fmt.Errorf("OpenDART operation %q은 지원하지 않습니다", operation)
	}
	allowed := map[string]bool{}
	for _, param := range spec.operation.Params {
		allowed[param.Name] = true
		if isRequired(param.Required) && strings.TrimSpace(params[param.Name]) == "" {
			return nil, fmt.Errorf("OpenDART %s에는 %s가 필요합니다", operation, param.Name)
		}
	}
	q := url.Values{}
	for name, value := range params {
		if !allowed[name] {
			return nil, fmt.Errorf("%s는 OpenDART %s의 요청변수가 아닙니다", name, operation)
		}
		if err := validateExternalParam(name, value); err != nil {
			return nil, err
		}
		if pattern := openDARTPatterns[name]; pattern != nil && !pattern.MatchString(value) {
			return nil, fmt.Errorf("%s=%q은 공식 형식이 아닙니다", name, value)
		}
		q.Set(name, value)
	}
	if err := validateBoundedPositive(params, "page_no", 0); err != nil {
		return nil, err
	}
	if err := validateBoundedPositive(params, "page_count", 100); err != nil {
		return nil, err
	}
	if operation == openDARTFindCompany {
		if corporateForm.Replace(params["corp_name"]) == "" {
			return nil, fmt.Errorf("corp_name에 회사 이름이 없습니다")
		}
		q.Del("corp_name")
	}
	return &externalRequest{path: spec.path, query: q, accept: "application/json,application/zip,application/xml"}, nil
}

// openDARTAnswer turns the provider envelope into an answer. "No matching
// record" is a successful lookup and is marked NoData; every other non-000
// status is a failure, so a caller cannot read an outage as an absence.
func openDARTAnswer(call externalCall, result *CallResult) error {
	operation := call.operation
	if operation == openDARTFindCompany && bytes.HasPrefix(result.rawBody, []byte("PK\x03\x04")) {
		body, err := findOpenDARTCompanies(result.rawBody, call.params["corp_name"])
		if err != nil {
			result.Body = nil
			return fmt.Errorf("OpenDART 고유번호 파일: %v", err)
		}
		result.ContentType, result.Body, result.NoData = "application/json", body, body["matched"] == 0
		return nil
	}
	root, _ := result.Body.(map[string]any)
	if wrapped, ok := root["result"].(map[string]any); ok {
		root = wrapped
	}
	status := fmt.Sprint(root["status"])
	switch {
	case root["status"] == nil:
		return fmt.Errorf("OpenDART status가 없습니다")
	case status == openDARTStatusNoData:
		result.NoData = true
		return nil
	case status != openDARTStatusOK || operation == openDARTFindCompany:
		return fmt.Errorf("status=%v message=%v", status, root["message"])
	}
	if operation == openDARTList {
		rows, ok := root["list"].([]any)
		if !ok {
			return fmt.Errorf("OpenDART 정상 응답에 list가 없습니다")
		}
		result.SourceLinks = map[string]string{}
		for _, row := range rows {
			item, _ := row.(map[string]any)
			if number := fmt.Sprint(item["rcept_no"]); openDARTReceiptNo.MatchString(number) {
				result.SourceLinks[number] = "https://dart.fss.or.kr/dsaf001/main.do?rcpNo=" + number
			}
		}
	}
	return nil
}

func findOpenDARTCompanies(archive []byte, name string) (map[string]any, error) {
	file, err := expandAnswer(archive)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	decoder := xml.NewDecoder(file)
	want := strings.ToLower(corporateForm.Replace(name))
	var exact, partial []any
	scanned, matched := 0, 0
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "list" {
			continue
		}
		var row struct {
			Code     string `xml:"corp_code"`
			Name     string `xml:"corp_name"`
			Stock    string `xml:"stock_code"`
			Modified string `xml:"modify_date"`
		}
		if err := decoder.DecodeElement(&row, &start); err != nil {
			return nil, err
		}
		scanned++
		got := strings.ToLower(corporateForm.Replace(row.Name))
		if !strings.Contains(got, want) {
			continue
		}
		matched++
		candidate := map[string]any{
			"corp_code": strings.TrimSpace(row.Code), "corp_name": strings.TrimSpace(row.Name),
			"stock_code": strings.TrimSpace(row.Stock), "modify_date": strings.TrimSpace(row.Modified),
		}
		if got == want {
			candidate["nameMatch"] = "same_name"
			exact = append(exact, candidate)
		} else {
			candidate["nameMatch"] = "contains_name"
			partial = append(partial, candidate)
		}
	}
	if scanned == 0 {
		return nil, fmt.Errorf("회사 목록이 비어 있습니다")
	}
	candidates := append(exact, partial...)
	if len(candidates) > maxOpenDARTCandidates {
		candidates = candidates[:maxOpenDARTCandidates]
	}
	return map[string]any{
		"candidates": candidates, "sameName": len(exact), "matched": matched,
		"returned": len(candidates), "scannedCompanies": scanned,
	}, nil
}
