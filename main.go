package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1392 — Archive of Possible Futures (demo, 2026-12-17)",
		"pt": "ARA 1392 — Arquivo de Futuros Possíveis (demo, 2026-12-17)",
		"es": "ARA 1392 — Archivo de Futuros Posibles (demo, 2026-12-17)",
	}
	fmt.Println(titles[lang])
	for _, r := range s.Reports {
		fmt.Printf("- %-12s %-38s risk %3d %-8s complete %5.1f%% expiry %d issues %s\n",
			r.ID, r.Title, r.RiskScore, r.RiskBand, r.CompletenessPct, r.RetentionExpiry,
			strings.Join(r.Issues, ","))
	}
	foot := map[string]string{
		"en": "%d records · %d complete · %d at risk · %d duplicates · %.1f KB total · integrity %.1f%%\n",
		"pt": "%d registros · %d completos · %d em risco · %d duplicados · %.1f KB no total · integridade %.1f%%\n",
		"es": "%d registros · %d completos · %d en riesgo · %d duplicados · %.1f KB en total · integridad %.1f%%\n",
	}
	fmt.Printf(foot[lang], s.Count, s.Complete, s.AtRisk, s.Duplicates, s.TotalKB, s.IntegrityPct)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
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
		fmt.Println("ara1392 1.0.0")
	case "demo":
		s, err := Archive(DemoRecords())
		if err != nil {
			fail(err)
		}
		printSummary(s, lang)
	case "archive", "arquivar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1392 archive exemplo/registros.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		var req archiveRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fail(err)
		}
		s, err := Archive(req.Records)
		if err != nil {
			fail(err)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoRecords())), 0o644); err != nil {
			fail(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | archive <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
