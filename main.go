package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printPlan(res PlanResult) {
	fmt.Printf("%d loaves x %.0fg = %.0fg dough · %s (%.0f%% hydration)\n",
		res.Loaves, res.LoafWeightG, res.TotalDoughG, res.Style, res.HydrationPct)
	fmt.Printf("flour %.1fg · water %.1fg · salt %.1fg · yeast %.1fg · flour/loaf %.1fg\n",
		res.FlourG, res.WaterG, res.SaltG, res.YeastG, res.FlourPerLoafG)
	fmt.Printf("bulk %d min · proof %d min · bake %d min at %d C · scoring: %s\n",
		res.BulkMin, res.ProofMin, res.BakeMin, res.BakeTempC, res.Scoring)
	for _, s := range res.Schedule {
		fmt.Printf("%s %s\n", s.Clock, s.Step)
	}
}

func main() {
	cmd := "demo"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	var err error
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1908 1.0.0")
	case "demo":
		fmt.Println("ARA 1908 — Bread Baking Planner (demo, 2026-12-18)")
		var res PlanResult
		res, err = buildPlan(demoRequest())
		if err == nil {
			printPlan(res)
		}
	case "plan":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: ara1908 plan exemplo/pao.json")
			os.Exit(2)
		}
		var raw []byte
		raw, err = os.ReadFile(os.Args[2])
		if err == nil {
			var req PlanRequest
			if err = json.Unmarshal(raw, &req); err == nil {
				var res PlanResult
				res, err = buildPlan(req)
				if err == nil {
					printPlan(res)
				}
			}
		}
	case "grafico":
		var res PlanResult
		res, err = buildPlan(demoRequest())
		if err == nil {
			svg := graficoSVG(res)
			if len(os.Args) > 2 {
				err = os.WriteFile(os.Args[2], []byte(svg), 0o644)
				if err == nil {
					fmt.Println("grafico written to " + os.Args[2])
				}
			} else {
				fmt.Print(svg)
			}
		}
	case "serve":
		err = serve()
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1908 [demo|plan <file>|grafico [path]|serve|--version]")
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
