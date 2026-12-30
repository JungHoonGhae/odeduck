package apicall

import (
	"net/http"

	"github.com/JungHoonGhae/odeduck/internal/fetch"
)

// NewDatasetCallerWithTransport lets external tests drive the public MCP path
// against fixture provider responses.
func NewDatasetCallerWithTransport(f *fetch.Client, baseURL string, credentials CredentialSource, transport http.RoundTripper) *DatasetCaller {
	return newDatasetCaller(f, baseURL, credentials, newExternalCaller(&http.Client{Transport: transport}, nil))
}
