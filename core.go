package main

import (
	"fmt"
	"math"
)

// PlanRequest is the JSON input shape (also exemplo/pao.json).
type PlanRequest struct {
	Loaves       int     `json:"loaves"`
	LoafWeightG  float64 `json:"loaf_weight_g"`
	HydrationPct float64 `json:"hydration_pct"`
	SaltPct      float64 `json:"salt_pct"`
	YeastPct     float64 `json:"yeast_pct"`
	TempC        float64 `json:"temp_c"`
	StartAt      string  `json:"start_at"`
}

type ScheduleStep struct {
	Clock string `json:"clock"`
	Step  string `json:"step"`
}

type PlanResult struct {
	Loaves        int            `json:"loaves"`
	LoafWeightG   float64        `json:"loaf_weight_g"`
	TotalDoughG   float64        `json:"total_dough_g"`
	FlourG        float64        `json:"flour_g"`
	WaterG        float64        `json:"water_g"`
	SaltG         float64        `json:"salt_g"`
	YeastG        float64        `json:"yeast_g"`
	FlourPerLoafG float64        `json:"flour_per_loaf_g"`
	HydrationPct  float64        `json:"hydration_pct"`
	Style         string         `json:"style"`
	Scoring       string         `json:"scoring"`
	BulkMin       int            `json:"bulk_min"`
	ProofMin      int            `json:"proof_min"`
	BakeTempC     int            `json:"bake_temp_c"`
	BakeMin       int            `json:"bake_min"`
	Schedule      []ScheduleStep `json:"schedule"`
	ProofCurve    []ProofPoint   `json:"proof_curve"`
}

type ProofPoint struct {
	TempC    float64 `json:"temp_c"`
	ProofMin int     `json:"proof_min"`
}

func demoRequest() PlanRequest {
	return PlanRequest{Loaves: 2, LoafWeightG: 800, HydrationPct: 72, SaltPct: 2.0,
		YeastPct: 0.8, TempC: 24, StartAt: "09:00"}
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// proofMinutes: base 60 min at 24 C and 1% yeast; ~2x per 10 C, inverse in yeast.
func proofMinutes(tempC, yeastPct float64) int {
	m := 60 * math.Pow(2, (24-tempC)/10) / yeastPct
	return int(math.Round(m))
}

func parseClock(s string) (int, error) {
	var h, m int
	if _, err := fmt.Sscanf(s, "%d:%d", &h, &m); err != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, fmt.Errorf("bad clock %q (use HH:MM)", s)
	}
	return h*60 + m, nil
}

func fmtClock(min int) string {
	m := ((min % 1440) + 1440) % 1440
	return fmt.Sprintf("%02d:%02d", m/60, m%60)
}

func buildPlan(req PlanRequest) (PlanResult, error) {
	if req.Loaves < 1 || req.Loaves > 50 {
		return PlanResult{}, fmt.Errorf("loaves must be 1..50")
	}
	if req.LoafWeightG < 100 || req.LoafWeightG > 5000 {
		return PlanResult{}, fmt.Errorf("loaf_weight_g must be 100..5000")
	}
	if req.HydrationPct < 40 || req.HydrationPct > 110 {
		return PlanResult{}, fmt.Errorf("hydration_pct must be 40..110")
	}
	if req.SaltPct <= 0 || req.SaltPct > 5 {
		return PlanResult{}, fmt.Errorf("salt_pct must be 0..5")
	}
	if req.YeastPct <= 0 || req.YeastPct > 5 {
		return PlanResult{}, fmt.Errorf("yeast_pct must be 0..5")
	}
	if req.TempC < 0 || req.TempC > 40 {
		return PlanResult{}, fmt.Errorf("temp_c must be 0..40")
	}
	total := float64(req.Loaves) * req.LoafWeightG
	// baker's percentages: flour = 100%
	flour := total / (1 + req.HydrationPct/100 + req.SaltPct/100 + req.YeastPct/100)
	style, scoring := "rustic country loaf", "single deep slash at 30 degrees"
	switch {
	case req.HydrationPct < 58:
		style, scoring = "firm sandwich / bagel-style dough", "no score, or shallow cross"
	case req.HydrationPct < 66:
		style, scoring = "classic pan / hearth loaf", "two parallel slashes"
	case req.HydrationPct >= 80:
		style, scoring = "high-hydration ciabatta style", "no score, dimple and flour dust"
	}
	bulk := proofMinutes(req.TempC, req.YeastPct) * 3 / 2
	proof := proofMinutes(req.TempC, req.YeastPct)
	bakeTemp := 230
	if req.LoafWeightG >= 1200 {
		bakeTemp = 220
	} else if req.LoafWeightG <= 400 {
		bakeTemp = 240
	}
	bakeMin := int(math.Round(18 + req.LoafWeightG/45))
	start := req.StartAt
	if start == "" {
		start = "09:00"
	}
	startMin, err := parseClock(start)
	if err != nil {
		return PlanResult{}, err
	}
	schedule := []ScheduleStep{
		{fmtClock(startMin), "mix and knead"},
		{fmtClock(startMin + 30), "bulk fermentation (folds every 30 min)"},
		{fmtClock(startMin + 30 + bulk), "shape loaves"},
		{fmtClock(startMin + 30 + bulk + proof), "score and bake"},
		{fmtClock(startMin + 30 + bulk + proof + bakeMin), "out of the oven, cool 1h"},
	}
	curve := []ProofPoint{}
	for t := 14.0; t <= 32.0; t += 2 {
		curve = append(curve, ProofPoint{TempC: t, ProofMin: proofMinutes(t, req.YeastPct)})
	}
	return PlanResult{
		Loaves: req.Loaves, LoafWeightG: req.LoafWeightG, TotalDoughG: round1(total),
		FlourG: round1(flour), WaterG: round1(flour * req.HydrationPct / 100),
		SaltG: round1(flour * req.SaltPct / 100), YeastG: round1(flour * req.YeastPct / 100),
		FlourPerLoafG: round1(flour / float64(req.Loaves)),
		HydrationPct:  req.HydrationPct, Style: style, Scoring: scoring,
		BulkMin: bulk, ProofMin: proof, BakeTempC: bakeTemp, BakeMin: bakeMin,
		Schedule: schedule, ProofCurve: curve,
	}, nil
}
