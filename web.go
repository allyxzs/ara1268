package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
)

//go:embed pagina.html
var paginaHTML string

const porta = 12680

func demoJSON() map[string]any {
	s := Demo()
	items := []map[string]any{}
	for _, it := range s.Items {
		items = append(items, map[string]any{"label": it.Title, "detail": it.Team,
			"days": it.DueInDays, "auto": it.AutomationCandidate, "value": it.MonthlyMinutes})
	}
	return map[string]any{
		"kpis":  []string{fmt.Sprint(s.Overdue), fmt.Sprint(s.DueWithin2Days), fmt.Sprintf("%.1f h", s.MonthlyHours)},
		"items": items, "summary": s,
	}
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"ok":true,"agente":"ara1268","porta":%d}`, porta)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(demoJSON())
	})
	mux.HandleFunc("/api/planejar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var in struct {
			Tasks []Task `json:"tasks"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		s, err := Plan(in.Tasks)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s)
	})
	return mux
}
