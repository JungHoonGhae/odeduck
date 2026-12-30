package apicall

import (
	"net/url"
	"slices"
	"strings"
)

// externalProvider is one outside institution in one file: how its LINK URL is
// recognized, where its key may go, how a request is described, how an answer
// is read, and which portal records doctor watches. Adding an institution means
// one such file and one entry in externalProviders.
type externalProvider struct {
	ExternalProviderAdapterInfo
	// auth is where the institution's own key is placed and the exact HTTPS
	// scope it may be sent below. The caller, the key store and the rule that
	// refuses a typed key all read this one declaration.
	auth ExternalAuthContract
	// keyHasDomain accepts the public domain registered together with the key.
	keyHasDomain bool
	// keyListedFirst keeps the established order of `odeduck provider-key`.
	keyListedFirst bool
	// contractFor does not fetch the publisher URL: it remains untrusted input,
	// and a match must be possible from the portal-supplied URL alone.
	contractFor func(target *url.URL) (*ExternalContract, bool)
	// request is nil while automatic calls are not possible.
	request func(call externalCall) (*externalRequest, error)
	// readAnswer returns an error unless the institution reported success.
	readAnswer func(call externalCall, result *CallResult) error
}

// externalProviders is the only place an institution is registered.
var externalProviders = []externalProvider{safetyKorea, vWorld, foodSafetyKorea, seoulOpenData, openDART}

// ExternalProviderAdapterInfo is the public maintenance inventory for one
// registered adapter. Doctor resolves every canary through data.go.kr and
// requires it to still produce this adapter ID.
type ExternalProviderAdapterInfo struct {
	ID       string                          `json:"id"`
	Revision int                             `json:"revision"`
	Provider string                          `json:"provider"`
	Canaries []ExternalProviderAdapterCanary `json:"canaries"`
}

// ExternalProviderAdapterCanary covers one materially different URL or
// credential variant. URL is the reviewed exact portal result: even a change
// that still matches is surfaced so a maintainer rechecks the provider docs.
type ExternalProviderAdapterCanary struct {
	Variant string `json:"variant"`
	PK      string `json:"pk"`
	URL     string `json:"url"`
}

// ExternalProviderAdapters returns a copy so diagnostics and documentation can
// enumerate coverage without being able to mutate matching order or canaries.
func ExternalProviderAdapters() []ExternalProviderAdapterInfo {
	infos := make([]ExternalProviderAdapterInfo, len(externalProviders))
	for i, provider := range externalProviders {
		infos[i] = provider.ExternalProviderAdapterInfo
		infos[i].Canaries = slices.Clone(provider.Canaries)
	}
	return infos
}

// ExternalProviderKey is one institution whose key may be stored and used.
type ExternalProviderKey struct {
	ID          string
	Provider    string
	Scope       string
	AllowDomain bool
}

// ExternalProviderKeys lists every key namespace. An institution that cannot be
// called, or whose scope is not HTTPS, is left out, so its key is never stored.
func ExternalProviderKeys() []ExternalProviderKey {
	var first, rest []ExternalProviderKey
	for _, p := range externalProviders {
		if p.request == nil || !strings.HasPrefix(p.auth.CredentialScope, "https://") {
			continue
		}
		key := ExternalProviderKey{ID: p.ID, Provider: p.Provider, Scope: p.auth.CredentialScope, AllowDomain: p.keyHasDomain}
		if p.keyListedFirst {
			first = append(first, key)
		} else {
			rest = append(rest, key)
		}
	}
	return append(first, rest...)
}

// ExternalKeyParameters names the query parameters that carry a key. Anyone who
// records requests refuses these names, whichever institution they belong to.
func ExternalKeyParameters() []string {
	var names []string
	for _, p := range externalProviders {
		if p.auth.Placement == "query" {
			names = append(names, p.auth.Name)
		}
	}
	return names
}

// knownExternalContract is deliberately a narrow, evidence-backed registry. A
// URL pattern is registered only after official application and authentication
// documents have been inspected. A known host at an unverified path retains the
// generic inspection_required handoff; hostname or URL words are never enough.
func knownExternalContract(target *url.URL) *ExternalContract {
	for _, provider := range externalProviders {
		contract, ok := provider.contractFor(target)
		if !ok {
			continue
		}
		contract.AdapterID, contract.AdapterRevision, contract.Provider = provider.ID, provider.Revision, provider.Provider
		if contract.Auth == nil {
			auth := provider.auth
			contract.Auth = &auth
		}
		return contract
	}
	return nil
}

// externalOperation ties a surfaced operation to its private endpoint, so the
// published contract and the request check read the same parameter table.
type externalOperation struct {
	operation ExternalOperation
	path      string
	fixed     map[string]string // query values the caller may not choose
	enums     map[string]map[string]bool
}

func findOperation(operations []externalOperation, name string) (externalOperation, bool) {
	i := slices.IndexFunc(operations, func(o externalOperation) bool { return o.operation.Name == name })
	if i < 0 {
		return externalOperation{}, false
	}
	return operations[i], true
}

func publicOperations(operations []externalOperation) []ExternalOperation {
	public := make([]ExternalOperation, len(operations))
	for i := range operations {
		public[i] = operations[i].operation
		public[i].Params = slices.Clone(public[i].Params)
	}
	return public
}

// providerURLShape applies the checks shared by every matcher. Individual
// adapters still decide whether HTTP is an observed legacy catalogue link or
// whether HTTPS is mandatory, and which exact path/query shapes are valid.
func providerURLShape(target *url.URL) (host, path string, ok bool) {
	if target == nil || target.User != nil || target.Fragment != "" {
		return "", "", false
	}
	host = strings.TrimSuffix(strings.ToLower(target.Hostname()), ".")
	path = strings.TrimSuffix(target.EscapedPath(), "/")
	switch strings.ToLower(target.Scheme) {
	case "http":
		if target.Port() != "" && target.Port() != "80" {
			return "", "", false
		}
	case "https":
		if target.Port() != "" && target.Port() != "443" {
			return "", "", false
		}
	default:
		return "", "", false
	}
	return host, path, true
}

func isHTTPS(target *url.URL) bool {
	return strings.EqualFold(target.Scheme, "https")
}

// providerQuery accepts only one non-empty value per allowed key. This keeps a
// familiar provider host with an unrelated action/query from inheriting an API
// contract. The returned map is safe for service-ID extraction.
func providerQuery(target *url.URL, required []string, allowed map[string]bool) (url.Values, bool) {
	values, err := url.ParseQuery(target.RawQuery)
	if err != nil {
		return nil, false
	}
	for key, value := range values {
		if !allowed[key] || len(value) != 1 || strings.TrimSpace(value[0]) == "" {
			return nil, false
		}
	}
	for _, key := range required {
		if len(values[key]) != 1 || strings.TrimSpace(values.Get(key)) == "" {
			return nil, false
		}
	}
	return values, true
}
