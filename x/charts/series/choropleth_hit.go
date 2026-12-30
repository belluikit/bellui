package series

import (
	"math"
	"sort"

	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/bellui/x/charts/v2/coord"
	"github.com/belluikit/bellui/x/charts/v2/internal/geojson"
	"github.com/belluikit/bellui/x/charts/v2/internal/polyfill"
)

// RegisterHitAreas registers one hit point per region that has data and is in
// view, at the centre of the region's largest polygon, or of the part of it in
// view when the centre isn't. The point's value is the region's
// index among them as X, its value as Y and its name as the label. The chart
// used to place them from a built-in list of about 25 countries, so every
// other region had no tooltip (#343). Until URL-backed GeoJSON has loaded
// there is nothing to register; the repaint that follows the load registers
// the regions.
func (s *ChoroplethSeries) RegisterHitAreas(collector HitAreaCollector, seriesIndex int, coordSys coord.System, plotRect coord.Rect) {
	if len(s.RegionData) == 0 {
		return
	}
	// Render has already asked for the data and handed the loader its
	// repaint, so this lookup starts nothing of its own.
	fc := (&choroplethRenderer{}).getGeoJSON(s, nil)
	if fc == nil {
		return
	}
	gc, ok := coordSys.(*coord.GeoCoord)
	if !ok { // the projection Render uses when no map shares one
		gc = coord.NewGeoCoord(s.MapCenter[0], s.MapCenter[1], s.MapZoom)
		gc.SetBounds(plotRect)
	}

	centres := s.regionCentres(fc)
	names := s.hitRegions(fc)
	points := make([]HitPoint, 0, len(names))
	for i, name := range names {
		c := centres[name]
		pos, ok := c.inView(gc, plotRect)
		if !ok {
			continue
		}
		points = append(points, HitPoint{
			DataIndex: i,
			PixelPos:  pos,
			Value:     HitValue{X: float64(i), Y: s.RegionData[name], Label: name},
		})
	}
	collector.AddHitPoints(seriesIndex, s.SeriesName, TypeChoropleth, points)
}

// hitRegions is the regions with data that the GeoJSON has, by name or ID, in
// the order of their hit points' DataIndex.
func (s *ChoroplethSeries) hitRegions(fc *geojson.FeatureCollection) []string {
	centres := s.regionCentres(fc)
	names := make([]string, 0, len(s.RegionData))
	for name := range s.RegionData {
		if _, ok := centres[name]; ok {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// regionCentres maps each feature's name and ID to the centre (lon, lat) of
// its largest polygon, caching the result for the collection: the country data
// set has thousands of rings.
func (s *ChoroplethSeries) regionCentres(fc *geojson.FeatureCollection) map[string]regionCentre {
	if s.centres != nil && s.centres.fc == fc {
		return s.centres.byName
	}
	byName := make(map[string]regionCentre, 2*len(fc.Features))
	for i := range fc.Features {
		f := &fc.Features[i]
		polygons, err := f.Geometry.Polygons()
		if err != nil {
			continue
		}
		c, ok := largestRing(polygons)
		if !ok {
			continue
		}
		if n := f.Name(); n != "" {
			byName[n] = c
		}
		if id := f.ID(); id != "" {
			if _, taken := byName[id]; !taken {
				byName[id] = c
			}
		}
	}
	s.centres = &regionCentres{fc: fc, byName: byName}
	return byName
}

// regionCentres caches ChoroplethSeries.regionCentres for one collection.
type regionCentres struct {
	fc     *geojson.FeatureCollection
	byName map[string]regionCentre
}

// regionCentre is a region's largest polygon and its centre (lon, lat).
type regionCentre struct {
	centre [2]float64
	ring   [][2]float64
}

// inView is where the region's hit point is drawn: its centre, or the centre
// of the part of it in the plot. A region with nothing in the plot has none.
func (c regionCentre) inView(gc *coord.GeoCoord, plot coord.Rect) (geo.Position, bool) {
	pos := gc.DataToPixel(c.centre[0], c.centre[1])
	if inView(pos, hitSlack, plot) {
		return pos, true
	}
	pts := make([]geo.Position, len(c.ring))
	for i, p := range c.ring {
		pts[i] = gc.DataToPixel(p[0], p[1])
	}
	part := polyfill.Clip(pts, plot)
	ring := make([][2]float64, len(part))
	for i, p := range part {
		ring[i] = [2]float64{float64(p.X), float64(p.Y)}
	}
	left, ok := largestRing([][][2]float64{ring})
	return geo.NewPos(float32(left.centre[0]), float32(left.centre[1])), ok
}

// largestRing is the ring with the largest area and its area centroid: the
// mainland rather than an outlying island, so a country's tooltip sits over the
// bulk of it.
func largestRing(rings [][][2]float64) (regionCentre, bool) {
	var best regionCentre
	bestArea := 0.0
	for _, ring := range rings {
		var a, cx, cy float64
		for i := range ring {
			p, q := ring[i], ring[(i+1)%len(ring)]
			cross := p[0]*q[1] - q[0]*p[1]
			a += cross
			cx += (p[0] + q[0]) * cross
			cy += (p[1] + q[1]) * cross
		}
		if area := math.Abs(a / 2); area > bestArea {
			bestArea = area
			best = regionCentre{centre: [2]float64{cx / (3 * a), cy / (3 * a)}, ring: ring}
		}
	}
	return best, bestArea > 0
}
