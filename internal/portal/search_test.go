package portal

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/JungHoonGhae/odeduck/internal/fetch"
)

func TestSearchDatasets(t *testing.T) {
	body, err := os.ReadFile("testdata/search-list.html")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/tcs/dss/selectDataSetList.do" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/html; charset=UTF-8")
		w.Write(body)
	}))
	defer srv.Close()

	c := New(fetch.New(fetch.WithDelay(0)), WithBaseURL(srv.URL))
	ds, err := c.SearchDatasets(context.Background(), SearchOptions{Keyword: "선거"})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(ds) == 0 {
		t.Fatal("expected at least one dataset from fixture")
	}
	for _, d := range ds {
		if d.PublicDataPk == "" || d.Title == "" {
			t.Errorf("dataset missing pk/title: %+v", d)
		}
	}
}

// The result list carries per-dataset metadata beside the <dl> — publisher, last
// update, view count and how many people applied for it. Without those a caller
// has to open every dataset page to judge anything.
func TestSearchDatasetsMetadata(t *testing.T) {
	body, err := os.ReadFile("testdata/search-list-meta.html")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=UTF-8")
		w.Write(body)
	}))
	defer srv.Close()

	ds, err := New(fetch.New(fetch.WithDelay(0)), WithBaseURL(srv.URL)).
		SearchDatasets(context.Background(), SearchOptions{Type: "API"})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(ds) == 0 {
		t.Fatal("no datasets parsed")
	}
	var withOrg, withMod, withView int
	for _, d := range ds {
		if d.Org != "" {
			withOrg++
		}
		if d.ModifiedAt != "" {
			withMod++
		}
		if d.ViewCount > 0 {
			withView++
		}
	}
	if withOrg == 0 {
		t.Error("제공기관 not parsed for any dataset")
	}
	if withMod == 0 {
		t.Error("수정일 not parsed for any dataset")
	}
	if withView == 0 {
		t.Error("조회수 not parsed for any dataset")
	}
}

func TestSearchDatasetsDetectsFileWithAutomaticOpenAPI(t *testing.T) {
	body := `<article class="apply-result-item">
		<div class="apply-result-link">
			<span class="krds-badge" data-ext="CSV">CSV</span>
			<span class="krds-badge bg-light-primary">JSON + XML</span>
			<a href="/data/15104801/fileData.do">장기요양기관 평가 결과</a>
		</div>
	</article>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	datasets, err := New(fetch.New(fetch.WithDelay(0)), WithBaseURL(srv.URL)).
		SearchDatasets(context.Background(), SearchOptions{Type: "FILE"})
	if err != nil {
		t.Fatal(err)
	}
	if len(datasets) != 1 || !datasets[0].HasOpenAPI {
		t.Fatalf("automatic OpenAPI not detected: %+v", datasets)
	}
	if got := strings.Join(datasets[0].Formats, ","); got != "CSV,JSON,XML" {
		t.Fatalf("formats = %q", got)
	}
}

// 포털 통합 검색은 파일데이터 묶음을 오픈API 묶음보다 먼저 보여 준다. 화면 순서를 그대로 이으면
// 파일이 다섯 건 이상일 때 API는 제목이 정확히 맞아도 6위 아래로 밀린다(2026-12-30 관측).
func TestSearchDatasetsMergesPortalGroupsByTitle(t *testing.T) {
	item := func(pk, kind, title string) string {
		return fmt.Sprintf(`<li class="apply-result-item"><div class="apply-result-link"><a href="/data/%s/%s.do">%s</a></div></li>`, pk, kind, title)
	}
	page := func(items ...string) string { return "<ul>" + strings.Join(items, "") + "</ul>" }
	tests := []struct {
		name, keyword, body, want string
	}{
		{"정확한 API가 무관한 파일보다 앞선다", "사업자등록 상태조회", page(
			item("1", "fileData", "나라장터 부정당제재 내역"), item("2", "fileData", "건설기계사업자 현황"),
			item("3", "openapi", "사업자등록정보 진위확인 및 상태조회 서비스"), item("4", "openapi", "방문판매 현황"),
		), "3,1,2,4"},
		{"같은 묶음 안의 포털 순서는 바꾸지 않는다", "상권 현황", page(
			item("1", "fileData", "점포 이력"), item("2", "fileData", "상권 현황"), item("3", "openapi", "점포 조회"),
		), "1,2,3"},
		{"제목 일치가 같으면 화면 순서를 지킨다", "버스 정류장", page(
			item("1", "fileData", "버스 정류장 위치"), item("2", "openapi", "버스 정류장 조회"),
		), "1,2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, tt.body) }))
			defer srv.Close()
			got, err := New(fetch.New(fetch.WithDelay(0)), WithBaseURL(srv.URL)).SearchDatasets(context.Background(), SearchOptions{Keyword: tt.keyword})
			if err != nil {
				t.Fatal(err)
			}
			var pks []string
			for _, d := range got {
				pks = append(pks, d.PublicDataPk)
			}
			if strings.Join(pks, ",") != tt.want {
				t.Fatalf("순서 = %v, want %s", pks, tt.want)
			}
		})
	}
}
