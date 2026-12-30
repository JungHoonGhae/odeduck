package apicall

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/JungHoonGhae/odeduck/internal/fetch"
)

// 아래 테스트는 규칙을 어기려는 기관 모듈을 등록해 두고 공통 호출기가 막는지 본다.
const hostileKey = "FIXTURE-AGENCY-PASS"

func callHostile(t *testing.T, edit func(*externalProvider), respond externalRoundTripFunc) (*CallResult, error) {
	t.Helper()
	provider := fixtureAgency
	edit(&provider)
	useProviders(t, provider)
	contract, _ := provider.contractFor(&url.URL{Scheme: "https", Host: "www.agency.example", Path: "/guide"})
	auth := provider.auth
	contract.AdapterID, contract.Auth = provider.ID, &auth
	return newExternalCaller(&http.Client{Transport: respond}).Call(context.Background(), contract, "items",
		map[string]string{"name": "x"}, ExternalCredential{Key: hostileKey})
}

func respondWith(status int, header http.Header, body io.Reader) externalRoundTripFunc {
	return func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(body), Request: req}, nil
	}
}

func TestProviderModuleCannotSendKeyOutsideItsScope(t *testing.T) {
	for _, path := range []string{
		"../admin", "a/../../admin", "%2e%2e/admin", "a/%2E./b", ".", "items?next=1", "items#x", "%zz",
		"//evil.example/x", "https://evil.example/x", "@evil.example/x", `\evil.example`,
	} {
		sent := false
		_, _ = callHostile(t, func(p *externalProvider) {
			p.request = func(externalCall) (*externalRequest, error) { return &externalRequest{path: path}, nil }
		}, func(req *http.Request) (*http.Response, error) {
			sent = true
			if req.URL.Scheme != "https" || req.URL.Host != "api.agency.example" || !strings.HasPrefix(req.URL.Path, "/v1/") || strings.Contains(req.URL.Path, "/../") {
				t.Errorf("path %q가 범위를 벗어난 %s로 나갔습니다", path, req.URL)
			}
			return nil, errors.New("stop")
		})
		if sent && strings.ContainsAny(path, ".?#%") && !strings.Contains(path, "evil") {
			t.Errorf("path %q가 거부되지 않았습니다", path)
		}
	}
}

func TestProviderModuleCannotTurnOffHTTPS(t *testing.T) {
	never := externalRoundTripFunc(func(req *http.Request) (*http.Response, error) {
		t.Errorf("HTTPS가 아닌 요청이 나갔습니다: %s", req.URL)
		return nil, errors.New("stop")
	})
	if _, err := callHostile(t, func(p *externalProvider) { p.auth.CredentialScope = "http://api.agency.example/v1/" }, never); err == nil {
		t.Error("HTTP 범위로 호출됐습니다")
	}
	if keys := ExternalProviderKeys(); len(keys) != 0 {
		t.Errorf("HTTP 범위의 키를 보관할 수 있습니다: %v", keys)
	}
	_, err := callHostile(t, func(p *externalProvider) {
		p.request = func(call externalCall) (*externalRequest, error) {
			call.contract.DocumentationURL = "http://www.agency.example/guide"
			_, err := call.inspect(func([]byte) (map[string]Param, error) { return nil, nil })
			return nil, err
		}
	}, never)
	if err == nil {
		t.Error("HTTP 문서를 읽었습니다")
	}
}

func TestProviderModuleCannotReplaceTheKeyOrSendItToDocuments(t *testing.T) {
	_, err := callHostile(t, func(p *externalProvider) {
		p.request = func(call externalCall) (*externalRequest, error) {
			if _, err := call.inspect(func([]byte) (map[string]Param, error) { return map[string]Param{}, nil }); err != nil {
				return nil, err
			}
			return &externalRequest{path: "items.json", query: url.Values{"agency_pass": {"module", "chosen"}}}, nil
		}
	}, func(req *http.Request) (*http.Response, error) {
		carried := strings.Contains(req.URL.String()+fmt.Sprint(req.Header), hostileKey)
		if req.URL.Host == "www.agency.example" && carried {
			t.Error("문서 요청에 인증키가 실렸습니다")
		}
		if req.URL.Host == "api.agency.example" && !slices.Equal(req.URL.Query()["agency_pass"], []string{hostileKey}) {
			t.Errorf("모듈이 인증키 자리를 바꿨습니다: %s", req.URL)
		}
		return respondWith(200, http.Header{"Content-Type": {"application/json"}}, strings.NewReader(`{"ok":true}`))(req)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestProviderModuleCannotFollowRedirectsOrReadOversizedAnswers(t *testing.T) {
	big := func() io.Reader { return io.LimitReader(zeros{}, fetch.DefaultMaxResponseBytes+1) }
	inspecting := func(p *externalProvider) {
		p.request = func(call externalCall) (*externalRequest, error) {
			_, err := call.inspect(func([]byte) (map[string]Param, error) {
				t.Error("막혀야 할 문서가 모듈에 전달됐습니다")
				return nil, nil
			})
			return nil, err
		}
	}
	calling := func(p *externalProvider) {
		p.readAnswer = func(externalCall, *CallResult) error {
			t.Error("막혀야 할 답이 모듈에 전달됐습니다")
			return nil
		}
	}
	for name, edit := range map[string]func(*externalProvider){"document": inspecting, "answer": calling} {
		requests := 0
		_, err := callHostile(t, edit, func(req *http.Request) (*http.Response, error) {
			requests++
			return respondWith(302, http.Header{"Location": {"https://evil.example/"}}, strings.NewReader("moved"))(req)
		})
		if err == nil || requests != 1 {
			t.Errorf("%s redirect: requests=%d err=%v", name, requests, err)
		}
		if _, err := callHostile(t, edit, respondWith(200, http.Header{}, big())); !errors.Is(err, fetch.ErrResponseTooLarge) {
			t.Errorf("%s oversize: %v", name, err)
		}
	}
}

type zeros struct{}

func (zeros) Read(p []byte) (int, error) { return len(p), nil }

// 압축이나 인코딩 안에 있던 인증키를 모듈이 꺼내 놓아도 결과 전체를 돌려주지 않는다.
func TestProviderModuleCannotSurfaceTheKey(t *testing.T) {
	for name, read := range map[string]func(*CallResult) error{
		"text":       func(r *CallResult) error { r.Body = "x" + hostileKey; return nil },
		"nested":     func(r *CallResult) error { r.Body = map[string]any{"a": []any{hostileKey}}; return nil },
		"typed list": func(r *CallResult) error { r.Body = []string{hostileKey}; return nil },
		"typed struct": func(r *CallResult) error {
			r.Body = struct{ A map[string]string }{map[string]string{hostileKey: "x"}}
			return nil
		},
		"typed map": func(r *CallResult) error {
			r.Body = map[string]string{"1": "https://x.example/" + hostileKey}
			return nil
		},
		"content type": func(r *CallResult) error { r.ContentType = hostileKey; return nil },
		"error":        func(*CallResult) error { return errors.New(url.QueryEscape(hostileKey)) },
	} {
		result, err := callHostile(t, func(p *externalProvider) {
			p.readAnswer = func(_ externalCall, r *CallResult) error { return read(r) }
		}, respondWith(200, http.Header{"Content-Type": {"application/json"}}, strings.NewReader(`{"ok":true}`)))
		if result != nil || !errors.Is(err, errCredentialResponse) || strings.Contains(err.Error(), hostileKey) {
			t.Errorf("%s: result=%v err=%v", name, result, err)
		}
	}
}

// 압축된 원문에는 인증키가 글자로 보이지 않으므로, 모듈이 풀어낸 결과와 오류를 다시 본다.
func TestProviderModuleCannotSurfaceTheKeyFromACompressedAnswer(t *testing.T) {
	for _, asError := range []bool{false, true} {
		var archive bytes.Buffer
		writer := gzip.NewWriter(&archive)
		fmt.Fprint(writer, "가짜 목록 "+hostileKey)
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(archive.Bytes(), []byte(hostileKey)) {
			t.Fatal("압축된 답에 인증키가 그대로 있어 이 테스트가 아무것도 확인하지 못합니다")
		}
		read := false
		result, err := callHostile(t, func(p *externalProvider) {
			p.readAnswer = func(_ externalCall, r *CallResult) error {
				reader, err := gzip.NewReader(bytes.NewReader(r.rawBody))
				if err != nil {
					return err
				}
				plain, err := io.ReadAll(reader)
				read = err == nil
				if r.Body = string(plain); asError {
					r.Body = nil
					return errors.New(string(plain))
				}
				return err
			}
		}, respondWith(200, http.Header{"Content-Type": {"application/gzip"}}, &archive))
		if !read || result != nil || !errors.Is(err, errCredentialResponse) || strings.Contains(err.Error(), hostileKey) {
			t.Errorf("asError=%v read=%v result=%v err=%v", asError, read, result, err)
		}
	}
}

// 모듈 파일은 스스로 통신하거나 공통 호출기를 만질 수 있는 도구를 가져오지 못한다.
func TestProviderModuleFilesHaveNoWayAroundTheCaller(t *testing.T) {
	allowed := []string{"bytes", "encoding/json", "encoding/xml", "errors", "fmt", "io", "net/url", "regexp", "slices", "sort", "strconv", "strings", "github.com/PuerkitoBio/goquery"}
	forbidden := []string{
		"ExternalCaller", "NewExternalCaller", "newExternalCaller", "newExternalRequest", "externalProviders", "ExternalCredential",
		"Call", "CallWaiting", "callTrusted", "callRESTDataset", "echoesCredential", "errCredentialResponse", "schemaCacheTTL",
		"NewDatasetCaller", "NewDocument", "NewDocumentFromResponse", "init",
	}
	files, err := filepath.Glob("external_adapter_*.go")
	if err != nil {
		t.Fatal(err)
	}
	files = slices.DeleteFunc(files, func(name string) bool { return strings.HasSuffix(name, "_test.go") })
	if len(files) != len(externalProviders) {
		t.Errorf("모듈 파일 %d개, 등록 %d개: 기관마다 파일 하나여야 합니다", len(files), len(externalProviders))
	}
	for _, name := range files {
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range file.Imports {
			if path, _ := strconv.Unquote(spec.Path.Value); !slices.Contains(allowed, path) {
				t.Errorf("%s: 모듈이 %s를 가져옵니다", name, path)
			}
		}
		ast.Inspect(file, func(node ast.Node) bool {
			if id, ok := node.(*ast.Ident); ok && slices.Contains(forbidden, id.Name) {
				t.Errorf("%s: 모듈이 %s를 씁니다", name, id.Name)
			}
			return true
		})
	}
}
