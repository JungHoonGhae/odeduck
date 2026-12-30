package catalog

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func sharedTestCatalog(titles ...string) *Catalog {
	c := &Catalog{SyncedAt: time.Now()}
	for i, title := range titles {
		c.Entries = append(c.Entries, Entry{PK: string(rune('1' + i)), Title: title, DataTypes: []string{"API"}, SvcType: SvcREST,
			OfficialAPI: &OfficialAPIContract{Operations: []OfficialAPIOperation{{}}}})
	}
	return c
}

func buildTestIndex(t *testing.T, c *Catalog) {
	t.Helper()
	index, err := BuildSemanticIndex(context.Background(), c, constantEmbedder{}, 10, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := index.Save(); err != nil {
		t.Fatal(err)
	}
}

type constantEmbedder struct{}

func (constantEmbedder) Model() string { return DefaultEmbeddingModel }
func (constantEmbedder) Embed(_ context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, len(texts))
	for i := range out {
		out[i] = []float32{1, 0}
	}
	return out, nil
}

func TestSharedFileLoadsOnceForConcurrentCallers(t *testing.T) {
	file := filepath.Join(t.TempDir(), "data")
	if err := os.WriteFile(file, []byte("one"), 0o600); err != nil {
		t.Fatal(err)
	}
	var shared sharedFile[string]
	var loads atomic.Int32
	load := func() (*string, error) {
		loads.Add(1)
		time.Sleep(20 * time.Millisecond)
		data, err := os.ReadFile(file)
		value := string(data)
		return &value, err
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if value, err := shared.get(file, load); err != nil || *value != "one" {
				t.Errorf("value = %v, error = %v", value, err)
			}
		}()
	}
	wg.Wait()
	if loads.Load() != 1 {
		t.Fatalf("loads = %d, want 1", loads.Load())
	}

	// Same size, so only the replaced file identity can reveal the change.
	replacement := file + ".new"
	if err := os.WriteFile(replacement, []byte("two"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(replacement, file); err != nil {
		t.Fatal(err)
	}
	if value, err := shared.get(file, load); err != nil || *value != "two" {
		t.Fatalf("after replacement value = %v, error = %v", value, err)
	}
}

func TestSharedFileRetriesAfterFailure(t *testing.T) {
	file := filepath.Join(t.TempDir(), "data")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	var shared sharedFile[string]
	failure := errors.New("load failed")
	if _, err := shared.get(file, func() (*string, error) { return nil, failure }); err != failure {
		t.Fatalf("error = %v", err)
	}
	want := "ok"
	if value, err := shared.get(file, func() (*string, error) { return &want, nil }); err != nil || *value != want {
		t.Fatalf("retry = %v, %v", value, err)
	}
}

func TestLoadSharesOneCatalogUntilReplaced(t *testing.T) {
	isolateConfigHome(t)
	if _, err := Load(); err != ErrNotSynced {
		t.Fatalf("missing catalogue error = %v", err)
	}
	if err := sharedTestCatalog("첫 자료").Save(); err != nil {
		t.Fatal(err)
	}
	first, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := Load(); again != first {
		t.Fatal("an unchanged catalogue was decoded again")
	}
	if err := sharedTestCatalog("새 자료").Save(); err != nil {
		t.Fatal(err)
	}
	replaced, err := Load()
	if err != nil || replaced.Entries[0].Title != "새 자료" {
		t.Fatalf("replaced catalogue = %+v, error = %v", replaced, err)
	}
	p, err := path()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err == nil {
		t.Fatal("a broken catalogue returned the previous copy")
	}
	if err := sharedTestCatalog("복구").Save(); err != nil {
		t.Fatal(err)
	}
	if restored, err := Load(); err != nil || restored.Entries[0].Title != "복구" {
		t.Fatalf("restored catalogue = %+v, error = %v", restored, err)
	}
}

// Run with -race: concurrent searches read the same decoded copies.
func TestConcurrentSearchesDoNotModifySharedCopies(t *testing.T) {
	isolateConfigHome(t)
	c := sharedTestCatalog("도서관 현황", "공원 현황", "병원 현황")
	if err := c.Save(); err != nil {
		t.Fatal(err)
	}
	buildTestIndex(t, c)
	loaded, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	index, err := LoadSemanticIndex(loaded)
	if err != nil {
		t.Fatal(err)
	}
	before := catalogDigest(loaded)
	plan := QueryPlan{Intent: "도서관 현황", Limit: 3}
	want, err := (Searcher{Embedder: constantEmbedder{}}).Search(context.Background(), loaded, plan, SearchOptions{Semantic: true, RequireSemantic: true})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cat, err := Load()
			if err != nil || cat != loaded {
				t.Errorf("catalogue not shared: %v", err)
				return
			}
			if idx, err := LoadSemanticIndex(cat); err != nil || idx != index {
				t.Errorf("index not shared: %v", err)
			}
			got, err := (Searcher{Embedder: constantEmbedder{}}).Search(context.Background(), cat, plan, SearchOptions{Semantic: true, RequireSemantic: true})
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("result differs: %v", err)
			}
			// Callers own the slices of a hit.
			got.Hits[0].DataTypes[0] = "CHANGED"
		}()
	}
	wg.Wait()
	if catalogDigest(loaded) != before {
		t.Fatal("a search modified the shared catalogue")
	}

	changed := sharedTestCatalog("도서관 현황", "공원 현황", "학교 현황")
	if err := changed.Save(); err != nil {
		t.Fatal(err)
	}
	if changed, err = Load(); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSemanticIndex(changed); err != ErrSemanticIndexStale {
		t.Fatalf("index of the previous catalogue error = %v", err)
	}
	buildTestIndex(t, changed)
	if _, err := LoadSemanticIndex(changed); err != nil {
		t.Fatalf("rebuilt index error = %v", err)
	}
}

func TestSearchSkipsIndexWhenOllamaIsUnreachable(t *testing.T) {
	isolateConfigHome(t)
	c := sharedTestCatalog("도서관 현황", "공원 현황")
	if err := c.Save(); err != nil {
		t.Fatal(err)
	}
	buildTestIndex(t, c)
	server := httptest.NewServer(http.NotFoundHandler())
	address := server.URL
	server.Close()
	t.Setenv("ODEDUCK_OLLAMA_URL", address)
	plan := QueryPlan{Intent: "도서관 현황", Limit: 2}

	skipped, err := (Searcher{}).Search(context.Background(), c, plan, SearchOptions{Semantic: true})
	if err != nil {
		t.Fatal(err)
	}
	indexPath, err := semanticIndexPath()
	if err != nil {
		t.Fatal(err)
	}
	if sharedIndex.cached(indexPath) != nil {
		t.Fatal("the index was decoded although nothing could embed the query")
	}
	index, err := LoadSemanticIndex(c)
	if err != nil {
		t.Fatal(err)
	}
	full, err := (Searcher{Index: index}).Search(context.Background(), c, plan, SearchOptions{Semantic: true})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(skipped.Hits, full.Hits) || !reflect.DeepEqual(skipped.Warnings, full.Warnings) ||
		skipped.Semantic.Status != full.Semantic.Status || skipped.Semantic.Detail != full.Semantic.Detail {
		t.Fatalf("skipped = %+v\nfull = %+v", skipped, full)
	}
	if !strings.Contains(skipped.Semantic.Detail, "Ollama 연결 실패") {
		t.Fatalf("detail = %q", skipped.Semantic.Detail)
	}
}
