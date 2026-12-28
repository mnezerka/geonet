package s2store

import (
	"fmt"
	"math"
)

func haversineDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6371e3 // Earth radius in meters
	phi1 := lat1 * math.Pi / 180
	phi2 := lat2 * math.Pi / 180
	deltaPhi := (lat2 - lat1) * math.Pi / 180
	deltaLambda := (lng2 - lng1) * math.Pi / 180

	a := math.Sin(deltaPhi/2)*math.Sin(deltaPhi/2) +
		math.Cos(phi1)*math.Cos(phi2)*math.Sin(deltaLambda/2)*math.Sin(deltaLambda/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c // distance in meters
}

// create edge with sorted point ids to avoid duplicates (reverse direction of track movement)
func edgeIdFromPointIds(from, to int64) S2EdgeKey {
	edgePoints := []int64{min(from, to), max(from, to)}
	return S2EdgeKey{edgePoints[0], edgePoints[1]}
}

func edgeIdToString(id S2EdgeKey) string {
	return fmt.Sprintf("%d-%d", id.P1, id.P2)
}

// bearing returns the forward azimuth in radians from point (lat1,lng1) to
// point (lat2,lng2). All coordinates are in degrees. The result is in the
// range [-π, +π].
func bearing(lat1, lng1, lat2, lng2 float64) float64 {
	phi1 := lat1 * math.Pi / 180
	phi2 := lat2 * math.Pi / 180
	deltaLambda := (lng2 - lng1) * math.Pi / 180

	x := math.Cos(phi2) * math.Sin(deltaLambda)
	y := math.Cos(phi1)*math.Sin(phi2) - math.Sin(phi1)*math.Cos(phi2)*math.Cos(deltaLambda)

	return math.Atan2(x, y)
}

// angularDiff returns the signed angular difference b-a normalised to [-π, +π].
func angularDiff(a, b float64) float64 {
	d := b - a
	for d > math.Pi {
		d -= 2 * math.Pi
	}
	for d < -math.Pi {
		d += 2 * math.Pi
	}
	return d
}

// directionScore returns a combined distance+direction score for a candidate
// location. When travelBearing is math.NaN() (direction unknown) the raw
// distance is returned unchanged. weight controls how strongly direction
// influences the score (0 = pure distance, 1 = balanced, 2 = strong bias).
//
// The penalty factor is (1 + weight*(1-cos(Δθ))/2):
//
//	ahead  (Δθ=0)   → factor 1.0          (no penalty)
//	side   (Δθ=π/2) → factor 1 + weight/2
//	behind (Δθ=π)   → factor 1 + weight   (maximum penalty)
func directionScore(distanceMeters, travelBearing, candidateBearing, weight float64) float64 {
	if math.IsNaN(travelBearing) || weight == 0 {
		return distanceMeters
	}
	delta := angularDiff(travelBearing, candidateBearing)
	penalty := 1 + weight*(1-math.Cos(delta))/2
	return distanceMeters * penalty
}
