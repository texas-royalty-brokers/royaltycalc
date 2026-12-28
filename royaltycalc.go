// Package royaltycalc provides calculation helpers for Texas oil and gas
// mineral rights and producing royalty interests, maintained by Texas Royalty Brokers.
//
// Learn more at https://texasroyaltybrokers.com
package royaltycalc

// NetMineralAcres computes net mineral acres from gross tract acres and mineral ownership fraction.
func NetMineralAcres(grossAcres, mineralFraction float64) float64 {
	return grossAcres * mineralFraction
}

// NetRevenueInterest computes Net Revenue Interest (NRI) from net mineral acres,
// pooled unit acres, and lease royalty rate (for example 0.25 for a 25% lease).
func NetRevenueInterest(netMineralAcres, unitAcres, royaltyRate float64) float64 {
	if unitAcres <= 0 {
		return 0
  }
	return (netMineralAcres / unitAcres) * royaltyRate
}

// MonthlyRoyalty estimates gross monthly royalty income from monthly production volume,
// realized unit price, and Net Revenue Interest.
func MonthlyRoyalty(monthlyVolume, unitPrice, nri float64) float64 {
	return monthlyVolume * unitPrice * nri
}






















