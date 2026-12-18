package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemo(t *testing.T) {
	s, err := Analyze(DemoItems())
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 6 || s.ReadinessPct != 42 || s.UrgentCount != 4 {
		t.Fatalf("unexpected summary: %+v", s)
	}
	if s.AvgLevel != 4.17 {
		t.Fatalf("avg %v", s.AvgLevel)
	}
	for i := 1; i < len(s.Items); i++ {
		if s.Items[i-1].Level < s.Items[i].Level {
			t.Fatal("items not sorted by level")
		}
	}
}

func TestErrors(t *testing.T) {
	if _, err := Analyze(nil); err == nil {
		t.Fatal("expected error on empty")
	}
	bad := DemoItems()
	bad[0].Kind = "unknown_kind"
	if _, err := Analyze(bad); err == nil {
		t.Fatal("expected error on kind")
	}
	bad = DemoItems()
	bad[0].Level = 9
	if _, err := Analyze(bad); err == nil {
		t.Fatal("expected error on level")
	}
}

func TestChartDeterministic(t *testing.T) {
	if ChartSVG(DemoItems()) != ChartSVG(DemoItems()) {
		t.Fatal("chart not deterministic")
	}
	if !strings.Contains(ChartSVG(DemoItems()), "ARA 1572") {
		t.Fatal("chart missing title")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{`"en":`, `"pt":`, `"es":`, "localStorage", "ara1572-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
	for _, key := range []string{"title", "subtitle", "hero", "indicators", "nextsteps", "run", "limits"} {
		re := regexp.MustCompile(`"` + key + `":`)
		if got := len(re.FindAllString(pageHTML, -1)); got != 3 {
			t.Fatalf("key %s appears %d times", key, got)
		}
	}
}

func TestReadmesAndExample(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(raw), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
	raw, err := os.ReadFile("exemplo/topics.json")
	if err != nil {
		t.Fatal(err)
	}
	var req analyzeRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		t.Fatal(err)
	}
	s, err := Analyze(req.Items)
	if err != nil || s.Count != 6 {
		t.Fatalf("example: %v %+v", err, s)
	}
}

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":15720`) {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
}
