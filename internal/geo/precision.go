package geo

import (
	"cmp"
	"math"
	"slices"
)

// SetPrecision snap-rounds a polygonal geometry to a grid with valid output:
// shells become clockwise, holes counter-clockwise, rings that touch themselves
// are split and collapsed parts disappear.
func (m Multi) SetPrecision(grid float64) Multi {
	scale := math.Round(1 / grid)
	snap := func(p Point) Point {
		return Point{math.Floor(float64(p[0]*scale)+0.5) / scale, math.Floor(float64(p[1]*scale)+0.5) / scale}
	}
	var result Multi
	for _, polygon := range m {
		hot := map[[2]int][]Point{}
		var vertices []Point
		for _, r := range polygon {
			for _, p := range r {
				vertices = append(vertices, snap(p))
			}
		}
		for i, r := range polygon {
			for j := 1; j < len(r); j++ {
				for k := i; k < len(polygon); k++ {
					for l := 1; l < len(polygon[k]); l++ {
						if (k > i || l > j+1) && properCrossing(r[j-1], r[j], polygon[k][l-1], polygon[k][l]) {
							vertices = append(vertices, snap(crossing(r[j-1], r[j], polygon[k][l-1], polygon[k][l])))
						}
					}
				}
			}
		}
		box := BoundsOf(vertices...)
		size := max(box.MaxX-box.MinX, box.MaxY-box.MinY) / math.Sqrt(float64(len(vertices))+1)
		size = max(size, grid)
		at := func(v float64) int { return int(math.Floor(v / size)) }
		seen := map[Point]bool{}
		for _, v := range vertices {
			if !seen[v] {
				seen[v] = true
				key := [2]int{at(v[0]), at(v[1])}
				hot[key] = append(hot[key], v)
			}
		}
		var rings []Ring
		for i, r := range polygon {
			var out Ring
			for j := 1; j < len(r); j++ {
				a, b := r[j-1], r[j]
				first, last := snap(a), snap(b)
				env := BoundsOf(a, b)
				var nodes []Point
				for x := at(env.MinX - grid); x <= at(env.MaxX+grid); x++ {
					for y := at(env.MinY - grid); y <= at(env.MaxY+grid); y++ {
						for _, v := range hot[[2]int{x, y}] {
							if v != first && v != last && crossesPixel(a, b, v, scale) {
								nodes = append(nodes, v)
							}
						}
					}
				}
				along := func(p Point) float64 {
					return float64((p[0]-a[0])*(b[0]-a[0])) + float64((p[1]-a[1])*(b[1]-a[1]))
				}
				slices.SortFunc(nodes, func(p, q Point) int { return cmp.Compare(along(p), along(q)) })
				for _, p := range append(append([]Point{first}, nodes...), last) {
					if len(out) == 0 || out[len(out)-1] != p {
						out = append(out, p)
					}
				}
			}
			for _, loop := range loops(out) {
				if len(loop) < 4 || signedArea(loop) == 0 {
					continue
				}
				clockwise := signedArea(loop) < 0
				shell := i == 0
				if clockwise != shell {
					slices.Reverse(loop)
				}
				rings = append(rings, loop)
			}
		}
		result = append(result, assemble(rings)...)
	}
	return result
}

// assemble separates the loops into shells and the holes inside them, then
// starts each ring at its second vertex, the order the committed files use.
func assemble(rings []Ring) []Polygon {
	rotate := func(r Ring) Ring {
		return append(append(Ring{}, r[1:]...), r[1])
	}
	var shells []Polygon
	var holes []Ring
	for i, r := range rings {
		inside := false
		for j, o := range rings {
			if i != j && math.Abs(signedArea(o)) > math.Abs(signedArea(r)) && contains(o, r) {
				inside = !inside
			}
		}
		if inside {
			if signedArea(r) < 0 {
				slices.Reverse(r)
			}
			holes = append(holes, r)
		} else {
			if signedArea(r) > 0 {
				slices.Reverse(r)
			}
			shells = append(shells, Polygon{rotate(r)})
		}
	}
	for _, hole := range holes {
		for i := range shells {
			if contains(shells[i][0], hole) {
				shells[i] = append(shells[i], rotate(hole))
				break
			}
		}
	}
	return shells
}

func contains(outer, inner Ring) bool {
	for _, p := range inner {
		if at := ringLocation(p, outer); at != 0 {
			return at > 0
		}
	}
	return false
}

func loops(path Ring) []Ring {
	var result []Ring
	var stack Ring
	index := map[Point]int{}
	for _, p := range path {
		if i, ok := index[p]; ok {
			loop := append(append(Ring{}, stack[i:]...), p)
			result = append(result, loop)
			for _, q := range stack[i+1:] {
				delete(index, q)
			}
			stack = stack[:i+1]
			continue
		}
		index[p] = len(stack)
		stack = append(stack, p)
	}
	return result
}

func properCrossing(a, b, c, d Point) bool {
	if !BoundsOf(a, b).Intersects(BoundsOf(c, d)) {
		return false
	}
	return orient(a, b, c)*orient(a, b, d) < 0 && orient(c, d, a)*orient(c, d, b) < 0
}

func crossing(a, b, c, d Point) Point {
	rx, ry := b[0]-a[0], b[1]-a[1]
	sx, sy := d[0]-c[0], d[1]-c[1]
	t := (float64((c[0]-a[0])*sy) - float64((c[1]-a[1])*sx)) / (float64(rx*sy) - float64(ry*sx))
	return Point{a[0] + float64(t*rx), a[1] + float64(t*ry)}
}

// crossesPixel reports whether segment ab passes through the half-open grid cell around v.
func crossesPixel(a, b, v Point, scale float64) bool {
	cx, cy := math.Round(v[0]*scale), math.Round(v[1]*scale)
	ax, ay := a[0]*scale-cx, a[1]*scale-cy
	dx, dy := b[0]*scale-cx-ax, b[1]*scale-cy-ay
	low, high := 0.0, 1.0
	for _, side := range [4][2]float64{{-dx, ax + 0.5}, {dx, 0.5 - ax}, {-dy, ay + 0.5}, {dy, 0.5 - ay}} {
		switch p, q := side[0], side[1]; {
		case p == 0:
			if q < 0 {
				return false
			}
		case p < 0:
			low = max(low, q/p)
		default:
			high = min(high, q/p)
		}
	}
	return low < high
}
