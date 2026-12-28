# royaltycalc

Go calculation helpers for oil and gas mineral rights and producing royalty interests across Texas, including the Permian Basin, Eagle Ford Shale, and Haynesville Shale.

Maintained by [Texas Royalty Brokers](https://texasroyaltybrokers.com) (https://texasroyaltybrokers.com).

## Functions

- `NetMineralAcres(grossAcres, mineralFraction)` computes net mineral acres from gross tract acreage and fractional ownership.
- `NetRevenueInterest(netMineralAcres, unitAcres, royaltyRate)` computes Net Revenue Interest (NRI) for a pooled unit.
- `MonthlyRoyalty(monthlyVolume, unitPrice, nri)` estimates gross monthly royalty revenue.

## License

MIT License.









