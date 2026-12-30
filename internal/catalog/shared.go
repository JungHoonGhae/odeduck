package catalog

import (
	"context"
	"net"
	"net/url"
	"os"
	"sync"
	"time"
)

// sharedFile keeps one decoded copy of a local file per process. The catalogue
// and the semantic index are hundreds of megabytes once decoded, and an MCP host
// commonly issues several searches at once, so every call decoding its own copy
// multiplied memory by the number of concurrent calls.
//
// Callers that arrive during a load wait for it instead of starting another. A
// replaced file is decoded again on the next call. A failed load is not kept.
// The returned value is shared: callers must treat it as read-only.
type sharedFile[T any] struct {
	mu    sync.Mutex
	path  string
	info  os.FileInfo
	value *T
}

func (s *sharedFile[T]) get(path string, load func() (*T, error)) (*T, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Stat before decoding: a file replaced meanwhile no longer matches this
	// identity, so the next call reads it again.
	info, err := os.Stat(path)
	if err == nil && s.matches(path, info) {
		return s.value, nil
	}
	s.path, s.info, s.value = "", nil, nil
	value, loadErr := load()
	if loadErr != nil {
		return nil, loadErr
	}
	if err == nil {
		s.path, s.info, s.value = path, info, value
	}
	return value, nil
}

// cached returns the current copy without loading one.
func (s *sharedFile[T]) cached(path string) *T {
	s.mu.Lock()
	defer s.mu.Unlock()
	if info, err := os.Stat(path); err == nil && s.matches(path, info) {
		return s.value
	}
	return nil
}

func (s *sharedFile[T]) matches(path string, info os.FileInfo) bool {
	return s.value != nil && s.path == path && os.SameFile(s.info, info) &&
		s.info.Size() == info.Size() && s.info.ModTime().Equal(info.ModTime())
}

var (
	sharedCatalog sharedFile[Catalog]
	sharedIndex   sharedFile[SemanticIndex]

	// matchedPair is the last catalogue and index whose digest was compared.
	// Hashing the catalogue re-encodes all of it, so an unchanged pair of shared
	// copies is not hashed again.
	matchedMu   sync.Mutex
	matchedPair struct {
		catalog *Catalog
		index   *SemanticIndex
	}
)

func indexMatchesCatalog(idx *SemanticIndex, c *Catalog) bool {
	catalogPath, err := path()
	// Only the shared copy is known to be unmodified since it was hashed.
	if err != nil || sharedCatalog.cached(catalogPath) != c {
		return idx.CatalogDigest == catalogDigest(c)
	}
	matchedMu.Lock()
	defer matchedMu.Unlock()
	if matchedPair.catalog == c && matchedPair.index == idx {
		return true
	}
	matchedPair.catalog, matchedPair.index = nil, nil // Do not keep a replaced copy alive.
	if idx.CatalogDigest != catalogDigest(c) {
		return false
	}
	matchedPair.catalog, matchedPair.index = c, idx
	return true
}

// unreachableEmbedder replays an already observed connection failure through the
// ordinary query-embedding path, so results stay those of a failed embedding.
type unreachableEmbedder struct{ err error }

func (unreachableEmbedder) Model() string { return "" }

func (e unreachableEmbedder) Embed(context.Context, []string) ([][]float32, error) {
	return nil, e.err
}

// ollamaUnreachable returns the embedding error when nothing answers at the
// Ollama address and no index is in memory yet. Without a query vector the index
// cannot be used, so decoding it would only cost memory. Any answer, or a slow
// server, is left to the ordinary path.
func ollamaUnreachable(ctx context.Context) error {
	indexPath, err := semanticIndexPath()
	if err != nil || sharedIndex.cached(indexPath) != nil {
		return nil
	}
	if info, err := os.Stat(indexPath); err != nil || info.Size() == 0 {
		return nil // The ordinary load reports a missing or broken index.
	}
	embedder := NewOllamaEmbedder(OllamaURLFromEnv(), "")
	target, err := url.Parse(embedder.baseURL)
	if err != nil {
		return nil // The ordinary path reports a malformed address.
	}
	port := target.Port()
	if port == "" {
		port = "80"
		if target.Scheme == "https" {
			port = "443"
		}
	}
	dialer := net.Dialer{Timeout: 2 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(target.Hostname(), port))
	if err == nil {
		conn.Close()
		return nil
	}
	if timeout, ok := err.(net.Error); ok && timeout.Timeout() || ctx.Err() != nil {
		return nil
	}
	// The real request decides, which also covers an address behind a proxy.
	_, err = embedder.Embed(ctx, nil)
	return err
}
