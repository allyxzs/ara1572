package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{"en": "ARA 1572 — Indigenous Rights Guide (demo, 2026-12-18)", "pt": "ARA 1572 — Guia de Direitos Indígenas (demo, 2026-12-18)", "es": "ARA 1572 — Guía de Derechos Indígenas (demo, 2026-12-18)"}
	fmt.Println(titles[lang])
	for _, it := range s.Items {
		fmt.Printf("- %s · %s · level %d/5 · %s · evidence %d\n", it.Name, it.Kind, it.Level, it.Status, it.Evidence)
	}
	fmt.Printf("%d records · readiness %d%% · urgent open %d · avg level %.2f\n", s.Count, s.ReadinessPct, s.UrgentCount, s.AvgLevel)
}

func langArg(args []string) string {
	for i, x := range args {
		if x == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1572 1.0.0")
	case "demo":
		s, err := Analyze(DemoItems())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "guide":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1572 guide exemplo/topics.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req analyzeRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Analyze(req.Items)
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
		if err := os.WriteFile(out, []byte(ChartSVG(DemoItems())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | guide <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
