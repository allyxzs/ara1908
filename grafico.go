package main

import (
	"fmt"
	"strings"
)

func graficoSVG(res PlanResult) string {
	maxMin := 1
	for _, p := range res.ProofCurve {
		if p.ProofMin > maxMin {
			maxMin = p.ProofMin
		}
	}
	var pts strings.Builder
	for i, p := range res.ProofCurve {
		x := 70 + float64(i)*620/float64(len(res.ProofCurve)-1)
		y := 330 - float64(p.ProofMin)/float64(maxMin)*240
		fmt.Fprintf(&pts, "%.1f,%.1f ", x, y)
	}
	var labels strings.Builder
	for i, p := range res.ProofCurve {
		if i%2 != 0 {
			continue
		}
		x := 70 + float64(i)*620/float64(len(res.ProofCurve)-1)
		fmt.Fprintf(&labels, `<text x="%.1f" y="358" fill="#c8d6e4" font-size="13" text-anchor="middle">%.0f°C</text>`, x, p.TempC)
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 390" font-family="sans-serif"><rect width="760" height="390" fill="#0b1220"/><text x="32" y="44" fill="#eef4fb" font-size="24" font-weight="bold">ARA 1908 · proof minutes vs kitchen temperature</text><polyline points="%s" fill="none" stroke="#22d3ee" stroke-width="5" stroke-linejoin="round"/>%s</svg>`+"\n",
		strings.TrimSpace(pts.String()), labels.String())
}
