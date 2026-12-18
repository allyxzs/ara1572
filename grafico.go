package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders level bars per record, deterministic byte-for-byte.
func ChartSVG(items []Item) string {
	s, _ := Analyze(items)
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 460" role="img" aria-label="ARA 1572 level by record">` + "\n")
	b.WriteString(`<rect width="880" height="460" fill="#0a0f16"/><text x="40" y="46" font-family="monospace" font-size="23" font-weight="700" fill="#f4f7fb">ARA 1572 — Indigenous Rights Guide (level 1-5)</text>` + "\n")
	for i, it := range s.Items {
		y := 80 + i*56
		w := float64(it.Level) / 5 * 430
		name := it.Name
		if len(name) > 34 {
			name = name[:34]
		}
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="14" fill="#c9d6e8">%s</text>`, y+22, name))
		b.WriteString(fmt.Sprintf(`<rect x="360" y="%d" width="%.1f" height="32" rx="9" fill="#f59e0b"/>`, y, w))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="15" font-weight="700" fill="#ffffff">%d/5</text>`+"\n", 372+w, y+22, it.Level))
	}
	b.WriteString(fmt.Sprintf(`<text x="40" y="440" font-family="monospace" font-size="14" fill="#a3e635">readiness %d%% · urgent open %d · fictional demo 2026-12-18</text>`+"\n", s.ReadinessPct, s.UrgentCount))
	b.WriteString("</svg>\n")
	return b.String()
}
