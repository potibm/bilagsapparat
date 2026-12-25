package domain

import "math"

// FullRateBasisPoints is 100 % in basis points.
const FullRateBasisPoints = 10000

// TaxFromNet returns the VAT for a net amount (minor units) at a rate in basis points, rounded half away
// from zero to the minor unit.
func TaxFromNet(net int64, rateBP int) int64 {
	return int64(math.Round(float64(net) * float64(rateBP) / FullRateBasisPoints))
}

// SplitGross splits a gross amount into net and VAT at the given rate. Net is rounded, VAT is the rest, so
// net + VAT always equals gross exactly (quick capture only knows the amount printed on the receipt).
func SplitGross(gross int64, rateBP int) (net, tax int64) {
	net = int64(math.Round(float64(gross) * FullRateBasisPoints / float64(FullRateBasisPoints+rateBP)))

	return net, gross - net
}
