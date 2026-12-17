package main

import (
	"fmt"
	"strings"
)

// GraficoSVG renders monthly minutes per task, deterministic byte for byte.
func GraficoSVG() string {
	s := Demo()
	max := 1.0
	for _, it := range s.Items {
		if it.MonthlyMinutes > max {
			max = it.MonthlyMinutes
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="880" height="420" viewBox="0 0 880 420">` + "\n")
	b.WriteString(`<rect width="880" height="420" fill="#120826"/>` + "\n")
	fmt.Fprintf(&b, `<text x="40" y="48" font-family="sans-serif" font-size="26" fill="#f1f5f9">ARA 1268 — monthly minutes per task</text>`+"\n")
	for i, it := range s.Items {
		y := 84 + i*62
		w := int(520 * it.MonthlyMinutes / max)
		fmt.Fprintf(&b, `<text x="40" y="%d" font-family="sans-serif" font-size="17" fill="#cbd5e1">%s</text>`+"\n", y+20, it.Title)
		fmt.Fprintf(&b, `<rect x="300" y="%d" width="%d" height="26" rx="13" fill="#a78bfa"/>`+"\n", y, w)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="sans-serif" font-size="17" fill="#f1f5f9">%.1f</text>`+"\n", 312+w, y+20, it.MonthlyMinutes)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
