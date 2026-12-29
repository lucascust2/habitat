// Package geo holds the planar geometry and projection the datasets need.
package geo

import (
	"errors"
	"math"
	"math/big"
)

type Point = [2]float64

type Ring = []Point

type Polygon []Ring

type Multi []Polygon

type Box struct{ MinX, MinY, MaxX, MaxY float64 }

func emptyBox() Box {
	return Box{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
}

func (b *Box) add(p Point) {
	b.MinX, b.MinY = min(b.MinX, p[0]), min(b.MinY, p[1])
	b.MaxX, b.MaxY = max(b.MaxX, p[0]), max(b.MaxY, p[1])
}

func BoundsOf(points ...Point) Box {
	b := emptyBox()
	for _, p := range points {
		b.add(p)
	}
	return b
}

func (b Box) Intersects(o Box) bool {
	return b.MinX <= o.MaxX && o.MinX <= b.MaxX && b.MinY <= o.MaxY && o.MinY <= b.MaxY
}

func (b Box) Has(p Point) bool {
	return p[0] >= b.MinX && p[0] <= b.MaxX && p[1] >= b.MinY && p[1] <= b.MaxY
}

func (m Multi) Bounds() Box {
	b := emptyBox()
	for _, p := range m {
		for _, q := range p[0] {
			b.add(q)
		}
	}
	return b
}

func (m Multi) GeoJSON() (string, any) {
	if len(m) == 1 {
		return "Polygon", m[0]
	}
	return "MultiPolygon", m
}

func Decode(kind string, coordinates any) (result Multi, err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("unsupported or malformed geometry: " + kind)
		}
	}()
	ring := func(v any) Ring {
		var r Ring
		for _, p := range v.([]any) {
			xy := p.([]any)
			r = append(r, Point{number(xy[0]), number(xy[1])})
		}
		return r
	}
	polygon := func(v any) Polygon {
		var p Polygon
		for _, r := range v.([]any) {
			p = append(p, ring(r))
		}
		return p
	}
	switch kind {
	case "Polygon":
		return Multi{polygon(coordinates)}, nil
	case "MultiPolygon":
		for _, p := range coordinates.([]any) {
			result = append(result, polygon(p))
		}
		return result, nil
	}
	return nil, errors.New("unsupported geometry: " + kind)
}

func number(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case interface{ Float64() (float64, error) }:
		f, err := x.Float64()
		if err != nil {
			panic(err)
		}
		return f
	}
	panic("not a number")
}

// orient is 1 when c is left of a to b, -1 when right and 0 when collinear.
func orient(a, b, c Point) int {
	left := float64((a[0] - c[0]) * (b[1] - c[1]))
	right := float64((a[1] - c[1]) * (b[0] - c[0]))
	det := left - right
	if bound := 1e-15 * (math.Abs(left) + math.Abs(right)); det > bound {
		return 1
	} else if det < -bound {
		return -1
	}
	exact := func(x float64) *big.Float { return big.NewFloat(x).SetPrec(2200) }
	diff := func(x, y float64) *big.Float { return new(big.Float).SetPrec(2200).Sub(exact(x), exact(y)) }
	l := new(big.Float).SetPrec(2200).Mul(diff(a[0], c[0]), diff(b[1], c[1]))
	r := new(big.Float).SetPrec(2200).Mul(diff(a[1], c[1]), diff(b[0], c[0]))
	return l.Cmp(r)
}

// signedArea is positive for counter-clockwise rings.
func signedArea(r Ring) float64 {
	if len(r) < 3 {
		return 0
	}
	sum, x0 := 0.0, r[0][0]
	for i := 1; i < len(r)-1; i++ {
		sum += float64((r[i][0] - x0) * (r[i+1][1] - r[i-1][1]))
	}
	return sum / 2
}

func (p Polygon) Area() float64 {
	area := math.Abs(signedArea(p[0]))
	for _, hole := range p[1:] {
		area -= math.Abs(signedArea(hole))
	}
	return area
}

func (m Multi) Area() float64 {
	sum := 0.0
	for _, p := range m {
		sum += p.Area()
	}
	return sum
}

func onSegment(p, a, b Point) bool {
	return orient(a, b, p) == 0 && BoundsOf(a, b).Has(p)
}

// ringLocation is 1 inside, 0 on the boundary and -1 outside.
func ringLocation(p Point, r Ring) int {
	inside := false
	for i := 1; i < len(r); i++ {
		a, b := r[i-1], r[i]
		if a[0] < p[0] && b[0] < p[0] {
			continue
		}
		if p == b {
			return 0
		}
		if a[1] == p[1] && b[1] == p[1] {
			if p[0] >= min(a[0], b[0]) && p[0] <= max(a[0], b[0]) {
				return 0
			}
			continue
		}
		if a[1] > p[1] && b[1] <= p[1] || b[1] > p[1] && a[1] <= p[1] {
			side := orient(a, b, p)
			if side == 0 {
				return 0
			}
			if b[1] < a[1] {
				side = -side
			}
			if side > 0 {
				inside = !inside
			}
		}
	}
	if inside {
		return 1
	}
	return -1
}

func (p Polygon) location(q Point) int {
	at := ringLocation(q, p[0])
	for _, hole := range p[1:] {
		if at != 1 {
			break
		}
		at = -ringLocation(q, hole)
	}
	return at
}

// Location is 1 inside, 0 on the boundary and -1 outside.
func (m Multi) Location(q Point) int {
	for _, p := range m {
		if at := p.location(q); at >= 0 {
			return at
		}
	}
	return -1
}

func segmentDistance(p, a, b Point) float64 {
	distance := func(x, y Point) float64 {
		dx, dy := x[0]-y[0], x[1]-y[1]
		return math.Sqrt(float64(dx*dx) + float64(dy*dy))
	}
	if a == b {
		return distance(p, a)
	}
	dx, dy := b[0]-a[0], b[1]-a[1]
	length := float64(dx*dx) + float64(dy*dy)
	r := (float64((p[0]-a[0])*dx) + float64((p[1]-a[1])*dy)) / length
	if r <= 0 {
		return distance(p, a)
	}
	if r >= 1 {
		return distance(p, b)
	}
	s := (float64((a[1]-p[1])*dx) - float64((a[0]-p[0])*dy)) / length
	return math.Abs(s) * math.Sqrt(length)
}

func (m Multi) Centroid() Point {
	var base Point
	var sumX, sumY, area float64
	add := func(r Ring, sign float64) {
		for i := 0; i+1 < len(r); i++ {
			a, b := r[i], r[i+1]
			twice := float64((a[0]-base[0])*(b[1]-base[1])) - float64((b[0]-base[0])*(a[1]-base[1]))
			weight := sign * twice
			sumX += float64(weight * (base[0] + a[0] + b[0]))
			sumY += float64(weight * (base[1] + a[1] + b[1]))
			area += weight
		}
	}
	for _, p := range m {
		base = p[0][0]
		for i, r := range p {
			sign := 1.0
			if (signedArea(r) > 0) == (i == 0) {
				sign = -1
			}
			add(r, sign)
		}
	}
	return Point{sumX / 3 / area, sumY / 3 / area}
}

func SegmentsCross(a, b, c, d Point) bool { return properCrossing(a, b, c, d) }
