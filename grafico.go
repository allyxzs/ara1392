package main

import (
	"fmt"
	"html"
	"strings"
)

// ChartSVG renders completeness (blue) and preservation-risk (amber/red) bars
// per record, sorted by risk desc. Deterministic byte-for-byte.
func ChartSVG(records []Record) string {
	s, err := Archive(records)
	if err != nil {
		return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 120"><rect width="880" height="120" fill="#040b1e"/></svg>` + "\n"
	}
	colors := map[string]string{"low": "#38bdf8", "medium": "#facc15", "high": "#fb923c", "critical": "#f43f5e"}
	h := 120 + len(s.Reports)*76
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 %d" role="img" aria-label="Completeness and preservation risk by record">`+"\n", h))
	b.WriteString(fmt.Sprintf(`<rect width="880" height="%d" fill="#040b1e"/><text x="40" y="46" font-family="monospace" font-size="23" font-weight="700" fill="#e6f0ff">ARA 1392 — completeness vs preservation risk</text>`+"\n", h))
	b.WriteString(`<rect x="40" y="62" width="18" height="12" rx="3" fill="#2563eb"/><text x="66" y="73" font-family="monospace" font-size="14" fill="#bfdbfe">completeness %</text><rect x="250" y="62" width="18" height="12" rx="3" fill="#fb923c"/><text x="276" y="73" font-family="monospace" font-size="14" fill="#fed7aa">risk score</text>` + "\n")
	// scale 0..100 -> x 300..760
	for _, th := range []float64{25, 50, 75} {
		x := 300 + th/100*460
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="88" x2="%.1f" y2="%d" stroke="#3b82f6" stroke-dasharray="5 5" opacity="0.45"/><text x="%.1f" y="%d" font-family="monospace" font-size="12" fill="#93c5fd">%.0f</text>`+"\n",
			x, x, h-28, x-8, h-10, th))
	}
	for i, r := range s.Reports {
		y := 96 + i*76
		cw := r.CompletenessPct / 100 * 460
		rw := float64(r.RiskScore) / 100 * 460
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="15" fill="#dbeafe">%s</text>`, y+18, html.EscapeString(r.ID)))
		b.WriteString(fmt.Sprintf(`<rect x="300" y="%d" width="%.1f" height="18" rx="6" fill="#2563eb"/>`, y, cw))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="14" font-weight="700" fill="#ffffff">%.1f%%</text>`, 310+cw, y+15, r.CompletenessPct))
		b.WriteString(fmt.Sprintf(`<rect x="300" y="%d" width="%.1f" height="18" rx="6" fill="%s"/>`, y+26, rw, colors[r.RiskBand]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="14" font-weight="700" fill="#ffffff">%d %s</text>`+"\n", 310+rw, y+41, r.RiskScore, r.RiskBand))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
