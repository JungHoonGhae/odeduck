package apicall

import (
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// This file finds a provider key somebody typed into a request or a record.
// Names come only from the registered institutions' auth declarations.

var (
	keyNameToken = regexp.MustCompile(`[A-Za-z0-9_-]+`)
	// A name counts only with a value behind it. Without ":" or "=" the value
	// must also look generated, so prose about a parameter stays readable.
	keyAssigned  = regexp.MustCompile(`^[\s"'\\]*[:=][\s"'\\]*([A-Za-z0-9%._~+/=-]{8,})`)
	keyBeside    = regexp.MustCompile(`^[\s"'\\]+([A-Za-z0-9%._~+/=-]{8,})`)
	keyValueRest = regexp.MustCompile(`^[^\s"'\\&]+`)
	urlEscape    = regexp.MustCompile(`%[0-9A-Fa-f]{2}`)
	urlHost      = regexp.MustCompile(`://(?:[^/?#@]*@)?([^/?#:&]*)`)
	anyDigit     = regexp.MustCompile(`[0-9]`)
)

func normalizeKeyName(name string) string {
	return strings.ToLower(strings.NewReplacer("_", "", "-", "", " ", "").Replace(name))
}

// IsExternalKeyName reports whether name carries a registered institution's
// key, whether that institution takes it in a query, path or header.
func IsExternalKeyName(name string) bool {
	name = normalizeKeyName(name)
	return slices.ContainsFunc(externalProviders, func(p externalProvider) bool {
		return p.auth.Name != "" && normalizeKeyName(p.auth.Name) == name
	})
}

// HoldsExternalKey reports whether text contains a registered key name with a
// value. A name that is just "key" is an ordinary word and an ordinary URL
// parameter, so it counts only for its own institution: in that institution's
// URL, in text naming it, or when the caller passes its adapter ID.
func HoldsExternalKey(text string, adapterIDs ...string) bool {
	_, found := maskExternalKeys(text, adapterIDs)
	return found
}

// MaskExternalKeys hides the values HoldsExternalKey finds and nothing else.
func MaskExternalKeys(text string, adapterIDs ...string) string {
	masked, _ := maskExternalKeys(text, adapterIDs)
	return masked
}

// ExternalKeyStorageHint tells a person where a key belongs instead.
func ExternalKeyStorageHint() string {
	var ids []string
	for _, key := range ExternalProviderKeys() {
		ids = append(ids, key.ID)
	}
	return "인증키는 요청이나 기록에 넣지 말고 사용자가 터미널에서 `odeduck provider-key set <" + strings.Join(ids, "|") + ">`로 저장하세요"
}

func maskExternalKeys(text string, adapterIDs []string) (string, bool) {
	original, found := text, false
	for range 4 {
		if masked, ok := maskPlainKeys(text, adapterIDs); ok {
			text, found = masked, true
		}
		// One stray percent sign must not hide an escaped assignment.
		decoded := urlEscape.ReplaceAllStringFunc(text, func(s string) string {
			plain, _ := url.PathUnescape(s)
			return plain
		})
		if decoded == text {
			break
		}
		text = decoded
	}
	if !found {
		return original, false
	}
	return text, true
}

func maskPlainKeys(text string, adapterIDs []string) (string, bool) {
	var out strings.Builder
	written, found := 0, false
	for _, at := range keyNameToken.FindAllStringIndex(text, -1) {
		if at[0] < written {
			continue
		}
		name, rest := normalizeKeyName(text[at[0]:at[1]]), text[at[1]:]
		value := keyAssigned.FindStringSubmatchIndex(rest)
		assigned := value != nil
		if !assigned {
			value = keyBeside.FindStringSubmatchIndex(rest)
		}
		if value == nil {
			continue
		}
		candidate := rest[value[2]:value[3]]
		if candidate == "REDACTED" {
			continue
		}
		generated := anyDigit.MatchString(candidate)
		if !slices.ContainsFunc(externalProviders, func(p externalProvider) bool {
			declared := normalizeKeyName(p.auth.Name)
			switch {
			case declared == "":
				return false
			case declared == "key":
				return name == declared && assigned && generated && len(candidate) >= 12 && keyBelongsTo(p, text, at[0], adapterIDs)
			default:
				return strings.HasSuffix(name, declared) && (assigned || generated || len(candidate) >= 16)
			}
		}) {
			continue
		}
		start := at[1] + value[2]
		out.WriteString(text[written:start])
		out.WriteString("REDACTED")
		written, found = start+len(keyValueRest.FindString(text[start:])), true
	}
	if !found {
		return text, false
	}
	return out.String() + text[written:], true
}

// keyBelongsTo decides whether a bare "key" at position is p's credential.
func keyBelongsTo(p externalProvider, text string, position int, adapterIDs []string) bool {
	before := text[strings.LastIndexAny(text[:position], " \t\r\n\"'<>(")+1 : position]
	// A URL may carry another one, such as VWorld's domain parameter.
	if hosts := urlHost.FindAllStringSubmatch(before, -1); hosts != nil {
		scope, err := url.Parse(p.auth.CredentialScope)
		return err == nil && scope.Host != "" && slices.ContainsFunc(hosts, func(host []string) bool {
			return strings.EqualFold(strings.TrimSuffix(host[1], "."), scope.Hostname())
		})
	}
	return slices.Contains(adapterIDs, p.ID) || strings.Contains(strings.ToLower(text), strings.ToLower(p.ID))
}

// maskedError keeps errors.Is and errors.As working on a cleaned message.
type maskedError struct {
	text string
	err  error
}

func (e *maskedError) Error() string { return e.text }
func (e *maskedError) Unwrap() error { return e.err }

func maskKeyError(err error, secret string, adapterIDs ...string) error {
	if err == nil {
		return nil
	}
	text := MaskExternalKeys(redactSecret(err.Error(), secret), adapterIDs...)
	if text == err.Error() {
		return err
	}
	return &maskedError{text: text, err: err}
}
