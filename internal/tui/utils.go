package tui

import "strings"

var classLabels = map[string]string{
	"fii":        "FII",
	"stock":      "STK",
	"stock-bdr":  "BDR",
	"cdb":        "CDB",
	"lca":        "LCA",
	"lci":        "LCI",
	"renda-fixa": "RF",
	"renda fixa": "RF",
}

func translateClass(class string) string {
	if class == "" {
		return "-"
	}
	if label, ok := classLabels[strings.ToLower(class)]; ok {
		return label
	}
	return strings.ToUpper(class)
}

func truncate(value string, width int) string {
	runes := []rune(value)
	if len(runes) <= width {
		return value
	}
	if width <= 1 {
		return string(runes[:width])
	}
	return string(runes[:width-1]) + "…"
}

func clamp(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
