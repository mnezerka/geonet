package config

import (
	"fmt"
)

type Configuration struct {
	SimplifyMinDistance   int64   // in meters
	MatchMaxDistance      int64   // in meters
	MatchDirectionWeight  float64 // direction bias for point matching (0=distance only, 1=balanced, 2=strong direction preference)
	InterpolationDistance int64   // in meters
	ShowPoints            bool    // render points to map
	ShowEdges             bool    // render edges to map
	ShowTrackColors       bool    // render tracks with different colors
	GeoJsonMergeEdges     bool    // export edge segments ans continuous line instead of individual lines
	SvgWidth              int
	SvgHeight             int
	SvgPadding            int
	SvgPointLabels        bool
	SvgEdgeLabels         bool
}

func (c *Configuration) ToString() string {
	return fmt.Sprintf("int-dist: %d, simplify-min-dist: %d, match-max-dist: %d, match-dir-weight: %.2f",
		c.InterpolationDistance,
		c.SimplifyMinDistance,
		c.MatchMaxDistance,
		c.MatchDirectionWeight,
	)
}

var Cfg = Configuration{
	SimplifyMinDistance:   50,
	MatchMaxDistance:      75,
	MatchDirectionWeight:  1.0,
	InterpolationDistance: 30,
	ShowPoints:            false,
	ShowEdges:             true,
	ShowTrackColors:       false,
	GeoJsonMergeEdges:     true,
	SvgWidth:              1000,
	SvgHeight:             1000,
	SvgPadding:            50,
	SvgPointLabels:        false,
	SvgEdgeLabels:         true,
}
