package s2store

import (
	"math"
	"testing"

	"mnezerka/geonet/config"
	"mnezerka/geonet/tracks"

	"github.com/stretchr/testify/assert"
)

// ---------------------------------------------------------------------------
// Unit tests for bearing / angularDiff / directionScore helpers
// ---------------------------------------------------------------------------

func TestBearingEast(t *testing.T) {
	// Two points at the same latitude, second one further east → bearing ≈ +π/2
	b := bearing(0, 0, 0, 1)
	assert.InDelta(t, math.Pi/2, b, 0.01)
}

func TestBearingNorth(t *testing.T) {
	// Two points at the same longitude, second one further north → bearing ≈ 0
	b := bearing(0, 0, 1, 0)
	assert.InDelta(t, 0, b, 0.01)
}

func TestAngularDiffZero(t *testing.T) {
	assert.InDelta(t, 0, angularDiff(1.0, 1.0), 1e-9)
}

func TestAngularDiffWrapsPositive(t *testing.T) {
	// 350° → 10° should give +20° (not -340°)
	a := 350 * math.Pi / 180
	b := 10 * math.Pi / 180
	diff := angularDiff(a, b)
	assert.InDelta(t, 20*math.Pi/180, diff, 1e-9)
}

func TestAngularDiffWrapsNegative(t *testing.T) {
	// 10° → 350° should give -20°
	a := 10 * math.Pi / 180
	b := 350 * math.Pi / 180
	diff := angularDiff(a, b)
	assert.InDelta(t, -20*math.Pi/180, diff, 1e-9)
}

func TestDirectionScoreNoBias(t *testing.T) {
	// weight=0 → score equals raw distance regardless of bearing
	score := directionScore(100, math.Pi/4, math.Pi, 0)
	assert.InDelta(t, 100.0, score, 1e-9)
}

func TestDirectionScoreNoBearingKnown(t *testing.T) {
	// NaN travel bearing → score equals raw distance
	score := directionScore(100, math.NaN(), math.Pi, 1.0)
	assert.InDelta(t, 100.0, score, 1e-9)
}

func TestDirectionScoreAhead(t *testing.T) {
	// candidate exactly ahead (Δθ=0) → no penalty, score == distance
	score := directionScore(100, math.Pi/4, math.Pi/4, 1.0)
	assert.InDelta(t, 100.0, score, 1e-9)
}

func TestDirectionScoreBehind(t *testing.T) {
	// candidate exactly behind (Δθ=π) → maximum penalty factor = 1 + weight
	score := directionScore(100, 0, math.Pi, 1.0)
	assert.InDelta(t, 200.0, score, 1e-6)
}

func TestDirectionScoreSide(t *testing.T) {
	// candidate at 90° → penalty factor = 1 + weight/2
	score := directionScore(100, 0, math.Pi/2, 1.0)
	assert.InDelta(t, 150.0, score, 1e-6)
}

// ---------------------------------------------------------------------------
// Integration test: NearestOneDirectional picks the ahead point over a closer
// behind point.
// ---------------------------------------------------------------------------

func TestNearestOneDirectionalPrefersAhead(t *testing.T) {
	si := NewSpatialIndex(15)

	// Reference origin
	originLat := 50.0
	originLng := 14.0

	// Travel direction: roughly east (bearing ≈ π/2)
	travelBearing := math.Pi / 2

	// locAhead is ~30 m to the east of the query point
	locAhead := NewLocation()
	locAhead.Id = 1
	locAhead.Lat = originLat
	locAhead.Lng = originLng + 0.00027 // ≈30 m east
	si.Add(locAhead)

	// locBehind is ~20 m to the west (directly behind), so it is geometrically
	// closer but in the opposite direction.
	locBehind := NewLocation()
	locBehind.Id = 2
	locBehind.Lat = originLat
	locBehind.Lng = originLng - 0.00018 // ≈20 m west
	si.Add(locBehind)

	result := si.NearestOneDirectional(originLat, originLng, 100, travelBearing, 1.0)

	assert.NotNil(t, result)
	assert.Equal(t, int64(1), result.Location.Id, "should prefer the ahead point despite it being farther away")
}

func TestNearestOneDirectionalFallsBackWhenNoBearing(t *testing.T) {
	si := NewSpatialIndex(15)

	originLat := 50.0
	originLng := 14.0

	locFar := NewLocation()
	locFar.Id = 1
	locFar.Lat = originLat
	locFar.Lng = originLng + 0.00027
	si.Add(locFar)

	locClose := NewLocation()
	locClose.Id = 2
	locClose.Lat = originLat
	locClose.Lng = originLng - 0.00009 // ≈10 m
	si.Add(locClose)

	// NaN bearing → behave like plain NearestOne
	result := si.NearestOneDirectional(originLat, originLng, 100, math.NaN(), 1.0)

	assert.NotNil(t, result)
	assert.Equal(t, int64(2), result.Location.Id, "without bearing should pick geometrically closest")
}

// ---------------------------------------------------------------------------
// Integration test: AddGpx uses direction when processing subsequent points.
// ---------------------------------------------------------------------------

func TestAddGpxDirectionWeight(t *testing.T) {
	cfg := config.Cfg
	cfg.MatchMaxDistance = 75
	cfg.MatchDirectionWeight = 1.0

	s := NewS2Store(&cfg)

	track := tracks.NewTrack("../test_data/t1.gpx")
	assert.Nil(t, s.AddGpx(track))

	// The network must still have at least two locations and one edge.
	locs := s.index.GetLocations()
	assert.True(t, len(locs) >= 2)

	edges := s.GetEdgesFiltered(nil)
	assert.True(t, len(edges) >= 1)
}
