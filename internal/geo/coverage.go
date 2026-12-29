package geo

// Coverage simplification uses the algorithm of the JTS Topology Suite
// (LICENSE-JTS.txt).

import (
	"cmp"
	"container/heap"
	"errors"
	"math"
	"slices"
)

type segment [2]Point

func comparePoints(a, b Point) int {
	return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1]))
}

func normalized(a, b Point) segment {
	if comparePoints(a, b) > 0 {
		a, b = b, a
	}
	return segment{a, b}
}

func ValidateCoverage(shapes []Multi) error {
	bad := errors.New("overlaps or inconsistent edges between areas")
	directed := map[segment]int{}
	var segments []segment
	owner := []int{}
	for i, m := range shapes {
		for _, p := range m {
			for k, r := range p {
				clockwise := signedArea(r) < 0
				for j := 1; j < len(r); j++ {
					a, b := r[j-1], r[j]
					// Keep the interior on the right whatever the ring orientation.
					if clockwise != (k == 0) {
						a, b = b, a
					}
					if a == b {
						continue
					}
					if _, ok := directed[segment{a, b}]; ok {
						return bad
					}
					directed[segment{a, b}] = i
					segments = append(segments, segment{a, b})
					owner = append(owner, i)
				}
			}
		}
	}
	boxes := make([]Box, len(segments))
	for i, s := range segments {
		boxes[i] = BoundsOf(s[0], s[1])
	}
	index := newGrid(boxes)
	for i, s := range segments {
		if _, shared := directed[segment{s[1], s[0]}]; shared {
			continue
		}
		box := BoundsOf(s[0], s[1])
		for _, j := range index.query(box) {
			o := segments[j]
			if int(j) == i {
				continue
			}
			if properCrossing(s[0], s[1], o[0], o[1]) {
				return bad
			}
			for _, p := range o {
				if p != s[0] && p != s[1] && onSegment(p, s[0], s[1]) {
					return bad
				}
			}
		}
		middle := Point{(s[0][0] + s[1][0]) / 2, (s[0][1] + s[1][1]) / 2}
		for k, m := range shapes {
			if k != owner[i] && m.Bounds().Has(middle) && m.Location(middle) > 0 {
				return bad
			}
		}
	}
	return nil
}

type grid struct {
	size  float64
	cells map[[2]int][]int32
	boxes []Box
}

func newGrid(boxes []Box) *grid {
	g := &grid{cells: map[[2]int][]int32{}, boxes: boxes}
	all, extent := emptyBox(), 0.0
	for _, b := range boxes {
		all.add(Point{b.MinX, b.MinY})
		all.add(Point{b.MaxX, b.MaxY})
		extent += max(b.MaxX-b.MinX, b.MaxY-b.MinY)
	}
	if len(boxes) == 0 {
		return g
	}
	spread := max(all.MaxX-all.MinX, all.MaxY-all.MinY) / math.Sqrt(float64(len(boxes)))
	g.size = max(2*extent/float64(len(boxes)), spread, 1e-9)
	for i, b := range boxes {
		g.span(b, func(k [2]int) { g.cells[k] = append(g.cells[k], int32(i)) })
	}
	return g
}

func (g *grid) span(b Box, visit func([2]int)) {
	for x := int(math.Floor(b.MinX / g.size)); x <= int(math.Floor(b.MaxX/g.size)); x++ {
		for y := int(math.Floor(b.MinY / g.size)); y <= int(math.Floor(b.MaxY/g.size)); y++ {
			visit([2]int{x, y})
		}
	}
}

func (g *grid) query(b Box) []int32 {
	var found []int32
	if g.size == 0 {
		return nil
	}
	g.span(b, func(k [2]int) {
		for _, id := range g.cells[k] {
			if g.boxes[id].Intersects(b) {
				found = append(found, id)
			}
		}
	})
	slices.Sort(found)
	return slices.Compact(found)
}

type edge struct {
	points []Point
	free   bool
	prev   []int
	next   []int
	size   int
}

func CoverageSimplify(shapes []Multi, tolerance float64) []Multi {
	rings := coverageEdges(shapes)
	simplifyEdges(rings.edges, tolerance*tolerance)
	result := make([]Multi, len(shapes))
	at := 0
	for i, m := range shapes {
		for _, p := range m {
			var polygon Polygon
			for _, r := range p {
				parts := rings.members[at]
				at++
				if parts == nil {
					polygon = append(polygon, r)
					continue
				}
				polygon = append(polygon, joinRing(parts))
			}
			result[i] = append(result[i], polygon)
		}
	}
	return result
}

type ringEdges struct {
	edges   []*edge
	members [][]*edge
}

func coverageEdges(shapes []Multi) ringEdges {
	count := map[Point]int{}
	boundary := map[segment]bool{}
	for _, m := range shapes {
		for _, p := range m {
			for _, r := range p {
				for _, v := range r[1:] {
					count[v]++
				}
				for j := 1; j < len(r); j++ {
					s := normalized(r[j-1], r[j])
					if boundary[s] {
						delete(boundary, s)
					} else {
						boundary[s] = true
					}
				}
			}
		}
	}
	nodes := map[Point]bool{}
	for v, n := range count {
		if n > 2 {
			nodes[v] = true
		}
	}
	degree := map[Point]int{}
	for s := range boundary {
		degree[s[0]]++
		degree[s[1]]++
	}
	for v, n := range degree {
		if n > 2 {
			nodes[v] = true
		}
	}
	var out ringEdges
	unique := map[segment]*edge{}
	lookup := func(key segment, points []Point, free bool) *edge {
		e := unique[key]
		if e == nil {
			e = &edge{points: points, free: free}
			unique[key] = e
			out.edges = append(out.edges, e)
		}
		return e
	}
	for _, m := range shapes {
		for _, p := range m {
			for _, r := range p {
				// Where a shared boundary leaves the outer one is also a node.
				last := boundary[normalized(r[len(r)-2], r[len(r)-1])]
				for i := 0; i < len(r)-1; i++ {
					is := boundary[normalized(r[i], r[i+1])]
					if is != last {
						nodes[r[i]] = true
					}
					last = is
				}
				points := slices.Compact(slices.Clone(r))
				if len(points) < 3 {
					out.members = append(out.members, nil)
					continue
				}
				var marks []int
				for i := 0; i < len(points)-1; i++ {
					if nodes[points[i]] {
						marks = append(marks, i)
					}
				}
				var parts []*edge
				if marks == nil {
					parts = []*edge{lookup(ringKey(points), slices.Clone(points), true)}
				} else {
					for i, start := range marks {
						end := marks[(i+1)%len(marks)]
						size := end - start + 1
						if start >= end {
							size = len(points) - start + end
						}
						pts := make([]Point, 0, size)
						for k, at := 0, start; k < size; k++ {
							pts = append(pts, points[at])
							if at++; at >= len(points) {
								at = 1
							}
						}
						var key segment
						if start == end {
							key = ringKey(points)
						} else {
							key = lineKey(points, start, end)
						}
						parts = append(parts, lookup(key, pts, false))
					}
				}
				out.members = append(out.members, parts)
			}
		}
	}
	return out
}

func distinct(points []Point, index int, forward bool, from Point) Point {
	i := index
	for {
		if forward {
			if i++; i >= len(points) {
				i = 0
			}
		} else {
			if i--; i < 0 {
				i = len(points) - 1
			}
		}
		if points[i] != from || i == index {
			return points[i]
		}
	}
}

func ringKey(points []Point) segment {
	high := 0
	for i := 1; i < len(points)-1; i++ {
		if comparePoints(points[high], points[i]) < 0 {
			high = i
		}
	}
	key := points[high]
	a, b := distinct(points, high, true, key), distinct(points, high, false, key)
	if comparePoints(a, b) < 0 {
		return segment{key, a}
	}
	return segment{key, b}
}

func lineKey(points []Point, start, end int) segment {
	if comparePoints(points[start], points[end]) < 0 {
		return segment{points[start], distinct(points, start, true, points[start])}
	}
	return segment{points[end], distinct(points, end, false, points[end])}
}

func joinRing(parts []*edge) Ring {
	var ring Ring
	for i, e := range parts {
		forward := true
		if len(parts) > 1 {
			if i > 0 {
				forward = ring[len(ring)-1] == e.points[0]
			} else if len(parts) > 2 {
				end, other := e.points[len(e.points)-1], parts[1].points
				forward = end == other[0] || end == other[len(other)-1]
			}
		}
		for k := range e.points {
			p := e.points[k]
			if !forward {
				p = e.points[len(e.points)-1-k]
			}
			if len(ring) == 0 || ring[len(ring)-1] != p {
				ring = append(ring, p)
			}
		}
	}
	return ring
}

type corner struct {
	area              float64
	index, prev, next int
}

type corners []corner

func (c corners) Len() int { return len(c) }
func (c corners) Less(i, j int) bool {
	return cmp.Or(cmp.Compare(c[i].area, c[j].area), cmp.Compare(c[i].index, c[j].index)) < 0
}
func (c corners) Swap(i, j int) { c[i], c[j] = c[j], c[i] }
func (c *corners) Push(x any)   { *c = append(*c, x.(corner)) }
func (c *corners) Pop() any {
	old := *c
	x := old[len(old)-1]
	*c = old[:len(old)-1]
	return x
}

func triangleArea(a, b, c Point) float64 {
	return math.Abs((float64((c[0]-a[0])*(b[1]-a[1])) - float64((b[0]-a[0])*(c[1]-a[1]))) / 2)
}

func inTriangle(a, b, c, p Point) bool {
	exterior := 1
	if orient(a, b, c) > 0 {
		exterior = -1
	}
	return orient(a, b, p) != exterior && orient(b, c, p) != exterior && orient(c, a, p) != exterior
}

func simplifyEdges(edges []*edge, tolerance float64) {
	type ref struct {
		edge  *edge
		index int
	}
	var refs []ref
	var boxes []Box
	for _, e := range edges {
		n := len(e.points)
		closed := e.points[0] == e.points[n-1]
		m := n
		if closed {
			m = n - 1
		}
		e.prev, e.next, e.size = make([]int, m), make([]int, m), m
		for i := range m {
			e.prev[i], e.next[i] = i-1, i+1
		}
		e.next[m-1] = -1
		if closed {
			e.prev[0], e.next[m-1] = m-1, 0
		}
		for i := range m {
			boxes = append(boxes, BoundsOf(e.points[i]))
			refs = append(refs, ref{e, i})
		}
	}
	index := newGrid(boxes)
	removed := map[*edge][]bool{}
	for _, e := range edges {
		removed[e] = make([]bool, len(e.next))
	}
	pairs := map[segment]map[*edge]bool{}
	notePair := func(e *edge) {
		if e.size != 2 {
			return
		}
		var pts []Point
		for i := range e.next {
			if !removed[e][i] {
				pts = append(pts, e.points[i])
			}
		}
		key := normalized(pts[0], pts[1])
		if pairs[key] == nil {
			pairs[key] = map[*edge]bool{}
		}
		pairs[key][e] = true
	}
	for _, e := range edges {
		notePair(e)
	}
	for _, e := range edges {
		n := len(e.points)
		closed := e.points[0] == e.points[n-1]
		minimum := 2
		if closed {
			minimum = 3
		}
		queue := &corners{}
		add := func(i int) {
			if !e.free && (i == 0 || i == n-1) {
				return
			}
			c := corner{index: i, prev: e.prev[i], next: e.next[i]}
			c.area = triangleArea(e.points[c.prev], e.points[i], e.points[c.next])
			if c.area <= tolerance {
				heap.Push(queue, c)
			}
		}
		first := 1
		if closed && e.free {
			first = 0
		}
		for i := first; i < n-1; i++ {
			add(i)
		}
		for queue.Len() > 0 && e.size > minimum {
			c := heap.Pop(queue).(corner)
			if e.prev[c.index] != c.prev || e.next[c.index] != c.next {
				continue
			}
			a, b, d := e.points[c.prev], e.points[c.index], e.points[c.next]
			blocked := false
			for _, id := range index.query(BoundsOf(a, b, d)) {
				r := refs[id]
				v := r.edge.points[r.index]
				if !removed[r.edge][r.index] && v != a && v != b && v != d && inTriangle(a, b, d, v) {
					blocked = true
					break
				}
			}
			if others := pairs[normalized(a, d)]; !blocked && (len(others) > 1 || len(others) == 1 && !others[e]) {
				blocked = true
			}
			if blocked {
				continue
			}
			e.next[c.prev], e.prev[c.next] = c.next, c.prev
			e.prev[c.index], e.next[c.index] = -1, -1
			removed[e][c.index] = true
			e.size--
			add(c.prev)
			add(c.next)
		}
		notePair(e)
	}
	for _, e := range edges {
		closed := e.points[0] == e.points[len(e.points)-1]
		var out []Point
		for i := range e.next {
			endpoint := !closed && (i == 0 || i == len(e.points)-1)
			if (endpoint || !removed[e][i]) && (len(out) == 0 || out[len(out)-1] != e.points[i]) {
				out = append(out, e.points[i])
			}
		}
		if closed {
			out = append(out, out[0])
		}
		e.points = out
	}
}
