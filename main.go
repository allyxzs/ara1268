package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{"en": "Team Assistant", "pt": "Assistente de Equipes", "es": "Asistente de Equipos"}
	fmt.Printf("ARA 1268 — %s (demo, 2026-12-17)\n", titles[lang])
	for _, it := range s.Items {
		fmt.Printf("- %-22s %-8s due %+3dd  %-9s %6.1f min/month\n", it.Title, it.Team, it.DueInDays, it.Status, it.MonthlyMinutes)
	}
	fmt.Printf("%d overdue · %d due within 2 days · %.1f h/month · %d automation candidates\n",
		s.Overdue, s.DueWithin2Days, s.MonthlyHours, s.AutomationCandidates)
}

func main() {
	args := os.Args[1:]
	lang := "en"
	for i, x := range args {
		if x == "--lang" && i+1 < len(args) {
			lang = args[i+1]
		}
	}
	if lang != "pt" && lang != "es" {
		lang = "en"
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1268 1.0.0")
	case "demo":
		printSummary(Demo(), lang)
	case "planejar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1268 planejar exemplo/tarefas.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in struct {
			Tasks []Task `json:"tasks"`
		}
		if err := json.Unmarshal(raw, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Plan(in.Tasks)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		fmt.Printf("ARA 1268 on http://127.0.0.1:%d\n", porta)
		if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | planejar <file> | grafico [out] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
}
