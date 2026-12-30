package apicall

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/JungHoonGhae/odeduck/internal/fetch"
)

var (
	ErrExternalRedirect = errors.New("external provider redirect가 차단되었습니다")
	ErrExternalProvider = errors.New("external provider가 오류를 반환했습니다")
)

const (
	schemaCacheTTL   = 5 * time.Minute
	schemaCacheLimit = 128
	// maxExpandedAnswer bounds what a compressed answer may grow into.
	maxExpandedAnswer = 256 << 20
)

// ExternalCredential is supplied by the local provider credential store. It is
// intentionally separate from ExternalContract so a spec can never serialize a
// secret. Domain is public VWorld key-registration metadata.
type ExternalCredential struct {
	Key    string
	Domain string
}

// ExternalCaller applies the safety rules every provider shares: the key goes
// only where the declared contract puts it, only over HTTPS, only below its
// exact scope; redirects are refused, answers are bounded, and an answer or
// error that repeats the key is withheld. A provider module describes a request
// and reads an answer. It never holds the key, the client or these rules, so it
// has no way to relax them.
type ExternalCaller struct {
	http        *http.Client
	schemaMu    sync.Mutex
	schemaCache map[string]cachedSchema
	now         func() time.Time
}

type cachedSchema struct {
	schema    map[string]Param
	expiresAt time.Time
}

// externalCall is everything a provider module may know about one call.
type externalCall struct {
	contract  *ExternalContract
	operation string
	params    map[string]string
	domain    string
	// keyMatches checks the key's documented shape without revealing it.
	keyMatches func(*regexp.Regexp) bool
	// inspect reads contract.DocumentationURL and remembers the parsed schema.
	inspect func(parse func([]byte) (map[string]Param, error)) (map[string]Param, error)
}

// externalRequest is a GET below the provider's credential scope. path is
// already escaped; the caller adds the origin and the key.
type externalRequest struct {
	path   string
	query  url.Values
	accept string
}

// NewExternalCaller builds the production caller.
func NewExternalCaller() *ExternalCaller {
	return newExternalCaller(fetch.NewHTTPClient(60 * time.Second))
}

func newExternalCaller(client *http.Client) *ExternalCaller {
	if client == nil {
		return &ExternalCaller{}
	}
	isolated := *client
	// Redirects are rejected rather than followed so no header, query or path
	// credential crosses an origin or path seam implicitly.
	isolated.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return &ExternalCaller{http: &isolated, schemaCache: map[string]cachedSchema{}, now: time.Now}
}

// Call invokes one operation proved by the selected provider module.
func (c *ExternalCaller) Call(ctx context.Context, contract *ExternalContract, operation string, params map[string]string, credential ExternalCredential) (*CallResult, error) {
	if c == nil || c.http == nil {
		return nil, fmt.Errorf("external caller가 초기화되지 않았습니다")
	}
	if contract == nil || contract.Auth == nil {
		return nil, fmt.Errorf("검증된 external provider contract가 필요합니다")
	}
	key := credential.Key
	if strings.TrimSpace(key) == "" {
		return nil, fmt.Errorf("%s provider credential이 비어 있습니다", contract.AdapterID)
	}
	i := slices.IndexFunc(externalProviders, func(p externalProvider) bool { return p.ID == contract.AdapterID })
	if i >= 0 && externalProviders[i].request == nil {
		return c.callLegacy(ctx, contract, operation, params, credential)
	}
	if i < 0 || externalProviders[i].request == nil {
		return nil, fmt.Errorf("provider adapter %q의 자동 호출은 구현되지 않았습니다", contract.AdapterID)
	}
	provider := externalProviders[i]
	if auth := contract.Auth; auth.Placement != provider.auth.Placement || auth.Name != provider.auth.Name || auth.CredentialScope != provider.auth.CredentialScope {
		return nil, fmt.Errorf("%s credential contract가 현재 구현과 일치하지 않습니다", provider.Provider)
	}
	if err := validateExternalParam(provider.Provider+" key", key); err != nil {
		return nil, err
	}
	call := externalCall{
		contract: contract, operation: operation, params: params, domain: credential.Domain,
		keyMatches: func(shape *regexp.Regexp) bool { return shape.MatchString(key) },
		inspect: func(parse func([]byte) (map[string]Param, error)) (map[string]Param, error) {
			return c.inspect(ctx, provider.Provider, contract, parse)
		},
	}
	described, err := provider.request(call)
	if err != nil {
		return nil, err
	}
	req, err := newExternalRequest(ctx, provider.auth, described, key)
	if err != nil {
		return nil, err
	}
	result, err := c.do(req, key)
	if err != nil {
		return result, err
	}
	if err = provider.readAnswer(call, result); err != nil {
		err = fmt.Errorf("%w: %s", ErrExternalProvider, err)
	}
	// Reading can surface text that do could not inspect, such as the contents of
	// a compressed file. Apply the same withhold-everything rule to it.
	if echoesCredential([]any{result.Body, result.ContentType, result.SourceLinks, fmt.Sprint(err)}, key) {
		return nil, errCredentialResponse
	}
	return result, err
}

func newExternalRequest(ctx context.Context, auth ExternalAuthContract, described *externalRequest, key string) (*http.Request, error) {
	path, query := described.path, maps.Clone(described.query)
	outside := !strings.HasPrefix(auth.CredentialScope, "https://") || !strings.HasSuffix(auth.CredentialScope, "/") || strings.ContainsAny(path, "?#")
	for _, segment := range strings.Split(path, "/") {
		plain, err := url.PathUnescape(segment)
		outside = outside || err != nil || plain == "." || plain == ".."
	}
	if outside {
		return nil, fmt.Errorf("요청 주소가 인증키를 보낼 수 있는 HTTPS 범위를 벗어났습니다")
	}
	switch auth.Placement {
	case "query":
		if query == nil {
			query = url.Values{}
		}
		query.Set(auth.Name, key)
	case "path":
		path = url.PathEscape(key) + "/" + path
	case "header":
	default:
		return nil, fmt.Errorf("인증키 위치 %q은 지원하지 않습니다", auth.Placement)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, auth.CredentialScope+path, nil)
	if err != nil {
		return nil, fmt.Errorf("external request URL 생성 실패: %s", redactSecret(err.Error(), key))
	}
	req.URL.RawQuery = query.Encode()
	req.Header.Set("Accept", described.accept)
	req.Header.Set("User-Agent", fetch.DefaultUserAgent)
	if auth.Placement == "header" {
		req.Header.Set(auth.Name, key)
	}
	return req, nil
}

// inspect reads the official page a contract names, without a credential, and
// caches only a schema that parsed. Failures are never remembered.
func (c *ExternalCaller) inspect(ctx context.Context, provider string, contract *ExternalContract, parse func([]byte) (map[string]Param, error)) (map[string]Param, error) {
	cacheKey := fmt.Sprintf("%s\x00%d\x00%s\x00%s", contract.AdapterID, contract.AdapterRevision, contract.ProviderServiceID, contract.DocumentationURL)
	now := c.now()
	c.schemaMu.Lock()
	cached, ok := c.schemaCache[cacheKey]
	c.schemaMu.Unlock()
	if ok && now.Before(cached.expiresAt) {
		return maps.Clone(cached.schema), nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, contract.DocumentationURL, nil)
	if err != nil {
		return nil, err
	}
	if req.URL.Scheme != "https" || req.URL.User != nil {
		return nil, fmt.Errorf("%s 공식 문서 주소가 HTTPS가 아닙니다", provider)
	}
	req.Header.Set("Accept", "text/html")
	req.Header.Set("User-Agent", fetch.DefaultUserAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s 요청인자 검사 실패: %w", provider, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s 요청인자 검사 HTTP %d", provider, resp.StatusCode)
	}
	body, err := readBounded(resp.Body)
	if err != nil {
		return nil, err
	}
	schema, err := parse(body)
	if err != nil {
		return nil, err
	}

	c.schemaMu.Lock()
	defer c.schemaMu.Unlock()
	maps.DeleteFunc(c.schemaCache, func(_ string, old cachedSchema) bool { return !now.Before(old.expiresAt) })
	if len(c.schemaCache) >= schemaCacheLimit {
		oldest := slices.MinFunc(slices.Collect(maps.Keys(c.schemaCache)), func(a, b string) int {
			return c.schemaCache[a].expiresAt.Compare(c.schemaCache[b].expiresAt)
		})
		delete(c.schemaCache, oldest)
	}
	c.schemaCache[cacheKey] = cachedSchema{schema: maps.Clone(schema), expiresAt: now.Add(schemaCacheTTL)}
	return schema, nil
}

func readBounded(body io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(body, fetch.DefaultMaxResponseBytes+1))
	if err == nil && int64(len(data)) > fetch.DefaultMaxResponseBytes {
		err = fetch.ErrResponseTooLarge
	}
	return data, err
}

func (c *ExternalCaller) do(req *http.Request, secret string) (*CallResult, error) {
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("external call %s: %s", redactSecret(req.URL.String(), secret), redactSecret(err.Error(), secret))
	}
	defer resp.Body.Close()
	body, err := readBounded(resp.Body)
	if errors.Is(err, fetch.ErrResponseTooLarge) {
		return nil, fmt.Errorf("%w: external provider (%d bytes 제한)", err, fetch.DefaultMaxResponseBytes)
	}
	if err != nil {
		return nil, err
	}
	result := &CallResult{
		Status:      resp.StatusCode,
		ContentType: resp.Header.Get("Content-Type"),
		rawBody:     body,
	}
	if strings.HasPrefix(strings.ToLower(result.ContentType), "image/") || strings.HasPrefix(strings.ToLower(result.ContentType), "application/octet-stream") {
		result.BodyEncoding = "base64"
		result.Body = base64.StdEncoding.EncodeToString(body)
	} else {
		result.Body = decodeBody(result.ContentType, body)
	}
	// Preserve source bytes, or withhold the entire response. Redaction would
	// invent replacement observations and miss JSON/XML-escaped credentials.
	if echoesCredential(result.Body, secret) || echoesCredential(string(body), secret) || echoesCredential(result.ContentType, secret) {
		return nil, errCredentialResponse
	}
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return result, fmt.Errorf("%w: HTTP %d", ErrExternalRedirect, resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return result, fmt.Errorf("%w: external provider status %d", ErrHTTPStatus, resp.StatusCode)
	}
	return result, nil
}

// expandAnswer opens the single XML file inside a compressed answer. The reader
// fails once the expanded size passes the shared bound.
func expandAnswer(archive []byte) (io.ReadCloser, error) {
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, err
	}
	if len(reader.File) != 1 {
		return nil, fmt.Errorf("XML 파일이 하나가 아닙니다 (%d개)", len(reader.File))
	}
	file, err := reader.File[0].Open()
	return &expandedAnswer{ReadCloser: file, left: maxExpandedAnswer}, err
}

type expandedAnswer struct {
	io.ReadCloser
	left int64
}

func (r *expandedAnswer) Read(p []byte) (int, error) {
	n, err := r.ReadCloser.Read(p)
	if r.left -= int64(n); r.left < 0 {
		return 0, fmt.Errorf("압축을 푼 크기가 제한을 넘었습니다")
	}
	return n, err
}

func validateBoundedNonNegative(params map[string]string, name string) error {
	value, ok := params[name]
	if !ok {
		return nil
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 0 {
		return fmt.Errorf("%s는 0 이상의 정수여야 합니다", name)
	}
	return nil
}

func validateBoundedPositive(params map[string]string, name string, max int) error {
	value, ok := params[name]
	if !ok {
		return nil
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 || (max > 0 && n > max) {
		if max > 0 {
			return fmt.Errorf("%s는 1~%d 정수여야 합니다", name, max)
		}
		return fmt.Errorf("%s는 1 이상의 정수여야 합니다", name)
	}
	return nil
}

func stringSet(values ...string) map[string]bool {
	set := make(map[string]bool, len(values))
	for _, value := range values {
		set[value] = true
	}
	return set
}

func validateExternalParam(name, value string) error {
	if strings.TrimSpace(value) == "" || len(value) > 4096 || strings.ContainsAny(value, "\r\n\x00") {
		return fmt.Errorf("%s는 비어 있지 않은 4096자 이하 단일 값이어야 합니다", name)
	}
	return nil
}

func redactSecret(value, secret string) string {
	if secret == "" {
		return value
	}
	variants := []string{
		secret,
		url.QueryEscape(secret),
		strings.ReplaceAll(url.QueryEscape(secret), "+", "%20"),
		url.PathEscape(secret),
	}
	for _, variant := range variants {
		if variant != "" {
			value = strings.ReplaceAll(value, variant, "REDACTED")
			value = strings.ReplaceAll(value, strings.ToLower(variant), "REDACTED")
		}
	}
	return value
}
