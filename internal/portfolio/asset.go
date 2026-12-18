package portfolio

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

type Asset struct {
	Symbol      string     `json:"symbol"`
	Label       string     `json:"label"`
	Quantity    int        `json:"quantity"`
	TotalCost   float64    `json:"totalCost"`
	AverageCost float64    `json:"averageCost"`
	Class       AssetClass `json:"class"`
}

// Name returns the display name for the asset.
func (a Asset) Name() string {
	if strings.TrimSpace(a.Symbol) == "" {
		return a.Label
	}
	return strings.ToUpper(strings.TrimSpace(a.Symbol))
}
