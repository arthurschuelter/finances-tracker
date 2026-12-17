package tui

import "strings"

type AssetClass string

const (
	ClassStock    AssetClass = "stock"
	ClassGlobal   AssetClass = "stock-bdr"
	ClassETF      AssetClass = "etf"
	ClassFII      AssetClass = "fii"
	ClassFix      AssetClass = "fix"
	ClassCDB      AssetClass = "cdb"
	ClassLCA      AssetClass = "lca"
	ClassLCI      AssetClass = "lci"
	ClassTreasure AssetClass = "treasure"
)

var classLabels = map[AssetClass]string{
	ClassStock:    "STK",
	ClassGlobal:   "BDR",
	ClassETF:      "ETF",
	ClassFII:      "FII",
	ClassFix:      "CDB",
	ClassLCA:      "LCA",
	ClassLCI:      "LCI",
	ClassTreasure: "TRS",
}

// ClassCDB: "CDB",
// ClassFix: "CDB/LCI/LCA",

func normalizeClass(class AssetClass) AssetClass {
	normalized := strings.ToLower(strings.TrimSpace(string(class)))
	normalized = strings.ReplaceAll(normalized, " ", "-")
	return AssetClass(normalized)
}

func translateClass(class AssetClass) string {
	class = normalizeClass(class)
	if class == "" {
		return "-"
	}
	if label, ok := classLabels[class]; ok {
		return label
	}
	return strings.ToUpper(string(class))
}
