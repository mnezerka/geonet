package s2store

import (
	"slices"
	"sort"

	"github.com/golang/geo/s1"
	"github.com/golang/geo/s2"
)

type Location struct {
	Id        int64             `json:"id"`
	Lat       float64           `json:"lat"`
	Lng       float64           `json:"lng"`
	Tracks    map[int64]bool    `json:"tracks"`
	Count     int               `json:"-"`
	Begin     bool              `json:"begin"`
	End       bool              `json:"end"`
	Crossing  bool              `json:"crossing"`
	Processed bool              `json:"-"`
	Edges     map[int64]*S2Edge `json:"-"`
}

type NearestResult struct {
	Location        *Location
	DistanceMeters  float64
	DirectionScore  float64 // combined score used for ranking; equals DistanceMeters when no direction is available
}

/////////////////////////////////////////////////////////// SpatialIndex

func NewLocation() *Location {
	l := &Location{}
	l.Edges = make(map[int64]*S2Edge)
	l.Tracks = make(map[int64]bool)
	return l
}

type SpatialIndex struct {
	data  map[s2.CellID][]*Location
	level int // S2 cell level for indexing
	flat  map[int64]*Location
}

func NewSpatialIndex(level int) *SpatialIndex {
	return &SpatialIndex{
		data:  make(map[s2.CellID][]*Location),
		level: level,
		flat:  make(map[int64]*Location), // flat structure - mapping of Location Id -> Location object (optional attribute, not related to S2 library)
	}
}

func (si *SpatialIndex) Add(loc *Location) {
	cell := s2.CellIDFromLatLng(s2.LatLngFromDegrees(loc.Lat, loc.Lng)).Parent(si.level)
	si.data[cell] = append(si.data[cell], loc)
	si.flat[loc.Id] = loc
}

func (si *SpatialIndex) Nearest(lat, lng float64, radiusMeters float64) []NearestResult {
	queryLatLng := s2.LatLngFromDegrees(lat, lng)
	queryPoint := s2.PointFromLatLng(queryLatLng)

	// Convert radius (meters) to angle (radians)
	angle := s1.Angle(radiusMeters / 6371000) // Earth's radius in meters

	// Create a spherical cap (disc on the globe)
	cap := s2.CapFromCenterAngle(queryPoint, angle)

	// Use RegionCoverer to find CellIDs intersecting the cap
	rc := &s2.RegionCoverer{
		MinLevel: si.level,
		MaxLevel: si.level,
		MaxCells: 20,
	}
	cellUnion := rc.Covering(cap)

	var results []NearestResult
	for _, cellID := range cellUnion {
		if locs, ok := si.data[cellID]; ok {
			for _, loc := range locs {
				dist := haversineDistance(lat, lng, loc.Lat, loc.Lng)
				if dist <= radiusMeters {
					results = append(results, NearestResult{
						Location:       loc,
						DistanceMeters: dist,
						DirectionScore: dist,
					})
				}
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].DistanceMeters < results[j].DistanceMeters
	})

	return results
}

func (si *SpatialIndex) NearestOne(lat, lng float64, radiusMeters float64) *NearestResult {
	queryLatLng := s2.LatLngFromDegrees(lat, lng)
	queryPoint := s2.PointFromLatLng(queryLatLng)

	angle := s1.Angle(radiusMeters / 6371000)
	cap := s2.CapFromCenterAngle(queryPoint, angle)

	rc := &s2.RegionCoverer{
		MinLevel: si.level,
		MaxLevel: si.level,
		MaxCells: 20,
	}
	cellUnion := rc.Covering(cap)

	var best *NearestResult
	for _, cellID := range cellUnion {
		if locs, ok := si.data[cellID]; ok {
			for _, loc := range locs {
				dist := haversineDistance(lat, lng, loc.Lat, loc.Lng)
				if dist <= radiusMeters && (best == nil || dist < best.DistanceMeters) {
					best = &NearestResult{
						Location:       loc,
						DistanceMeters: dist,
						DirectionScore: dist,
					}
				}
			}
		}
	}

	return best
}

// NearestOneDirectional finds the best matching location within radiusMeters,
// taking into account the current direction of travel. travelBearing is the
// forward azimuth in radians derived from the last two resolved track points
// (use math.NaN() when the direction is not yet known, e.g. for the first two
// points of a track). directionWeight controls how strongly the bearing
// difference penalises off-course candidates (0 = pure distance, 1 = balanced,
// 2 = strong directional preference).
//
// Each candidate's DirectionScore is computed as:
//
//	score = distance * (1 + weight*(1-cos(Δθ))/2)
//
// where Δθ is the angle between travelBearing and the bearing from the query
// point to the candidate. The candidate with the lowest score is returned.
func (si *SpatialIndex) NearestOneDirectional(lat, lng float64, radiusMeters float64, travelBearing float64, directionWeight float64) *NearestResult {
	queryLatLng := s2.LatLngFromDegrees(lat, lng)
	queryPoint := s2.PointFromLatLng(queryLatLng)

	angle := s1.Angle(radiusMeters / 6371000)
	cap := s2.CapFromCenterAngle(queryPoint, angle)

	rc := &s2.RegionCoverer{
		MinLevel: si.level,
		MaxLevel: si.level,
		MaxCells: 20,
	}
	cellUnion := rc.Covering(cap)

	var best *NearestResult
	for _, cellID := range cellUnion {
		if locs, ok := si.data[cellID]; ok {
			for _, loc := range locs {
				dist := haversineDistance(lat, lng, loc.Lat, loc.Lng)
				if dist > radiusMeters {
					continue
				}
				candidateBearing := bearing(lat, lng, loc.Lat, loc.Lng)
				score := directionScore(dist, travelBearing, candidateBearing, directionWeight)
				if best == nil || score < best.DirectionScore {
					best = &NearestResult{
						Location:       loc,
						DistanceMeters: dist,
						DirectionScore: score,
					}
				}
			}
		}
	}

	return best
}

func (si *SpatialIndex) Remove(loc *Location) {

	cell := s2.CellIDFromLatLng(s2.LatLngFromDegrees(loc.Lat, loc.Lng)).Parent(si.level)

	locations, ok := si.data[cell]
	if !ok {
		return
	}

	// Find and remove by exact match
	for i, l := range locations {
		if l.Id == loc.Id {
			// Remove from slice
			//si.data[cell] = append(locations[:i], locations[i+1:]...)
			si.data[cell] = slices.Delete(locations, i, i+1)
			break
		}
	}

	// Clean up empty cell list
	if len(si.data[cell]) == 0 {
		delete(si.data, cell)
	}

	delete(si.flat, loc.Id)
}

func (si *SpatialIndex) RemoveByIds(ids []int64) {
	for _, id := range ids {
		if loc, ok := si.flat[id]; ok {
			si.Remove(loc)
		}
	}
}

func (si *SpatialIndex) GetLocations() map[int64]*Location {
	return si.flat
}

func (si *SpatialIndex) GetLocationsByIds(ids []int64) []*Location {
	result := make([]*Location, 0, len(ids))
	for _, id := range ids {
		if loc, ok := si.flat[id]; ok {
			result = append(result, loc)
		}
	}
	return result
}

func (si *SpatialIndex) GetLocationsFiltered(filter func(l *Location) bool) []*Location {
	result := []*Location{}

	for _, loc := range si.flat {
		if filter(loc) {
			result = append(result, loc)
		}
	}
	return result
}

func (si *SpatialIndex) GetLocation(id int64) *Location {
	l, ok := si.flat[id]
	if ok {
		return l
	}
	return nil
}

func (si *SpatialIndex) GetFirstLocation(filter func(l *Location) bool) *Location {

	for _, loc := range si.flat {
		if filter(loc) {
			return loc
		}
	}

	return nil
}

func (si *SpatialIndex) SetLocationsNotProcessed() {
	for _, loc := range si.flat {
		loc.Processed = false
	}
}
