package main

import (
	"os"
	"strings"
	"testing"
)

func TestRiskBand(t *testing.T) {
	cases := []struct {
		v int
		s string
	}{{0, "low"}, {24, "low"}, {25, "medium"}, {50, "high"}, {75, "critical"}, {100, "critical"}}
	for _, c := range cases {
		if RiskBand(c.v) != c.s {
			t.Errorf("%d: %s != %s", c.v, RiskBand(c.v), c.s)
		}
	}
}

func TestArchiveDemo(t *testing.T) {
	s, err := Archive(DemoRecords())
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 6 || s.Complete != 4 || s.AtRisk != 2 || s.Duplicates != 2 || s.TotalKB != 102408 {
		t.Fatalf("summary %+v", s)
	}
	if s.MeanCompleteness != 88.9 || s.MeanRisk != 30 || s.IntegrityPct != 70 {
		t.Fatalf("means %+v", s)
	}
	// sorted by risk desc: critical paper record first
	if s.Reports[0].ID != "FUT-2040-02" || s.Reports[0].RiskScore != 100 || s.Reports[0].RiskBand != "critical" {
		t.Fatalf("first %+v", s.Reports[0])
	}
	if s.Reports[1].ID != "FUT-2028-06" || s.Reports[1].RiskScore != 65 || s.Reports[1].RetentionExpiry != 2025 {
		t.Fatalf("second %+v", s.Reports[1])
	}
	if len(s.DuplicateChecksums) != 1 || s.DuplicateChecksums[0] != "sha256:aa01" || len(s.DuplicateIDs) != 0 {
		t.Fatalf("dups %+v", s)
	}
}

func TestArchiveScoring(t *testing.T) {
	// single source +15 only; complete metadata
	s, err := Archive([]Record{{ID: "A", Title: "t", Year: 2026, Type: "pdf", Tags: []string{"x"},
		Checksum: "c", SizeKB: 10, RetentionYears: 5, Source: "only-one"}})
	if err != nil {
		t.Fatal(err)
	}
	r := s.Reports[0]
	if r.RiskScore != 15 || r.RiskBand != "low" || r.CompletenessPct != 100 || r.RetentionExpiry != 2031 {
		t.Fatalf("%+v", r)
	}
	if len(r.Issues) != 1 || r.Issues[0] != "single_source" {
		t.Fatalf("issues %v", r.Issues)
	}
	// duplicate id detection
	s, err = Archive([]Record{
		{ID: "A", Title: "one", Year: 2026},
		{ID: "A", Title: "two", Year: 2026},
	})
	if err != nil || s.Duplicates != 2 || len(s.DuplicateIDs) != 1 {
		t.Fatalf("dup id %+v %v", s, err)
	}
}

func TestArchiveErrors(t *testing.T) {
	bad := [][]Record{
		nil,
		{{Title: "no id", Year: 2026}},
		{{ID: "A", Year: 2026}},
		{{ID: "A", Title: "t", Year: 1800}},
		{{ID: "A", Title: "t", Year: 2300}},
		{{ID: "A", Title: "t", Year: 2026, SizeKB: -1}},
		{{ID: "A", Title: "t", Year: 2026, RetentionYears: -2}},
	}
	for i, recs := range bad {
		if _, err := Archive(recs); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoRecords()), ChartSVG(DemoRecords())
	if a != b || !strings.Contains(a, "FUT-2040-02") || !strings.Contains(a, "completeness") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1392-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "document.documentElement.lang"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	keys := []string{"title", "subtitle", "capsule", "integrity", "ringhint", "indicators", "records",
		"complete", "atrisk", "duplicates", "totalkb", "shelves", "risk", "completeness", "expiry",
		"noexpiry", "try", "tryhint", "archive", "limits", "low", "medium", "high", "critical", "ok", "err"}
	for _, key := range keys {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
	for _, limit := range []string{"not predictions", "não são previsões", "no son predicciones"} {
		if !strings.Contains(pageHTML, limit) {
			t.Errorf("page missing limit %q", limit)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "13920"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
