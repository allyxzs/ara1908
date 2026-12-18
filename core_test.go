package main

import (
	"math"
	"strings"
	"testing"
)

func TestDemoBakersPercentages(t *testing.T) {
	res, err := buildPlan(demoRequest())
	if err != nil {
		t.Fatal(err)
	}
	sum := res.FlourG + res.WaterG + res.SaltG + res.YeastG
	if math.Abs(sum-res.TotalDoughG) > 0.5 {
		t.Errorf("ingredients %.1f != total %.1f", sum, res.TotalDoughG)
	}
	if math.Abs(res.WaterG/res.FlourG-0.72) > 0.01 {
		t.Errorf("hydration ratio off: %v", res.WaterG/res.FlourG)
	}
	if res.BakeTempC != 230 || len(res.Schedule) != 5 {
		t.Errorf("bake/schedule: %+v", res)
	}
}

func TestProofTemperatureAndYeast(t *testing.T) {
	if proofMinutes(14, 1) <= proofMinutes(24, 1) {
		t.Error("colder should proof longer")
	}
	if proofMinutes(24, 2) >= proofMinutes(24, 1) {
		t.Error("more yeast should proof faster")
	}
	if proofMinutes(24, 1) != 60 {
		t.Errorf("baseline = %d", proofMinutes(24, 1))
	}
}

func TestStyleByHydration(t *testing.T) {
	req := demoRequest()
	req.HydrationPct = 85
	res, _ := buildPlan(req)
	if !strings.Contains(res.Style, "ciabatta") {
		t.Errorf("style = %s", res.Style)
	}
	req.HydrationPct = 52
	res, _ = buildPlan(req)
	if !strings.Contains(res.Style, "firm") {
		t.Errorf("style = %s", res.Style)
	}
}

func TestValidation(t *testing.T) {
	req := demoRequest()
	req.Loaves = 0
	if _, err := buildPlan(req); err == nil {
		t.Error("expected error for 0 loaves")
	}
	req = demoRequest()
	req.HydrationPct = 200
	if _, err := buildPlan(req); err == nil {
		t.Error("expected error for hydration")
	}
	req = demoRequest()
	req.StartAt = "25:99"
	if _, err := buildPlan(req); err == nil {
		t.Error("expected error for clock")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	res, _ := buildPlan(demoRequest())
	a := graficoSVG(res)
	if a != graficoSVG(res) || !strings.Contains(a, "<svg") || !strings.Contains(a, "proof minutes") {
		t.Error("grafico not deterministic svg")
	}
}
