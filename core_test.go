package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoSummary(t *testing.T) {
	s := Demo()
	if s.Overdue != 1 || s.DueWithin2Days != 2 || s.AutomationCandidates != 4 {
		t.Fatalf("summary = %+v", s)
	}
	if s.MonthlyHours < 17.7 || s.MonthlyHours > 17.9 {
		t.Fatalf("monthly hours = %v", s.MonthlyHours)
	}
	if s.Items[0].Title != "Weekly report" || s.Items[0].Status != "overdue" {
		t.Fatalf("first item = %+v", s.Items[0])
	}
}

func TestPlanValidation(t *testing.T) {
	if _, err := Plan(nil); err == nil {
		t.Fatal("empty should fail")
	}
	if _, err := Plan([]Task{{"X", "T", 0, 0, 10}}); err == nil {
		t.Fatal("zero frequency should fail")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "Weekly report") {
		t.Fatal("grafico not deterministic")
	}
}

func TestTrilingualPageAndReadmes(t *testing.T) {
	for _, k := range []string{"k_title: ", "k_sub: ", "k_hero: ", "k_kpi1: ", "k_kpi2: ", "k_kpi3: ", "k_action: ", "k_all: ", "k_ok: ", "k_err: ", "k_note: ", "k_overdue: ", "k_today: ", "k_in: ", "k_days: ", "k_auto: "} {
		if strings.Count(paginaHTML, k) != 3 {
			t.Fatalf("key %s appears %d times, want 3 (en/pt/es)", k, strings.Count(paginaHTML, k))
		}
	}
	for _, frag := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1268-lang"} {
		if !strings.Contains(paginaHTML, frag) {
			t.Fatalf("page missing %s", frag)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(raw), link) {
				t.Fatalf("%s missing link %s", f, link)
			}
		}
	}
}
