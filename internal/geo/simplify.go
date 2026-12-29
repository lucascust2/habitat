package geo

// Topology-preserving simplification uses the algorithm of the JTS Topology
// Suite (LICENSE-JTS.txt).

import "slices"

type taggedSegment struct {
	a, b  Point
	index int
	gone  bool
}

type taggedLine struct {
	points  []Point
	minimum int
	ring    bool
	input   []*taggedSegment
	result  []*taggedSegment
}

func (l *taggedLine) size() int {
	if len(l.result) == 0 {
		return 0
	}
	return len(l.result) + 1
}

type simplifier struct {
	lines     []*taggedLine
	output    []*taggedSegment
	tolerance float64
}

func simplifyLines(lines [][]Point, rings []bool, tolerance float64) [][]Point {
	s := &simplifier{tolerance: tolerance}
	for i, points := range lines {
		l := &taggedLine{points: points, minimum: 2, ring: rings[i]}
		if len(points) > 1 && points[0] == points[len(points)-1] {
			l.minimum = 4
		}
		for j := 1; j < len(points); j++ {
			l.input = append(l.input, &taggedSegment{a: points[j-1], b: points[j], index: j - 1})
		}
		s.lines = append(s.lines, l)
	}
	result := make([][]Point, len(lines))
	for i, l := range s.lines {
		if len(l.points) > 0 {
			s.section(l, 0, len(l.points)-1, 0)
			if l.ring && l.points[0] == l.points[len(l.points)-1] {
				s.endpoint(l)
			}
		}
		if len(l.result) > 0 {
			for _, seg := range l.result {
				result[i] = append(result[i], seg.a)
			}
			result[i] = append(result[i], l.result[len(l.result)-1].b)
		}
	}
	return result
}

func (s *simplifier) section(l *taggedLine, i, j, depth int) {
	depth++
	if i+1 == j {
		seg := *l.input[i]
		l.result = append(l.result, &seg)
		return
	}
	valid := !(l.size() < l.minimum && depth+1 < l.minimum)
	distance, far := -1.0, i
	for k := i + 1; k < j; k++ {
		if d := segmentDistance(l.points[k], l.points[i], l.points[j]); d > distance {
			distance, far = d, k
		}
	}
	if distance > s.tolerance {
		valid = false
	}
	a, b := l.points[i], l.points[j]
	if valid && !s.crossesOutput(a, b) && !s.crossesInput(a, b, l, i, j) && !s.jumps(l, a, b, l.points[i:j+1]) {
		seg := &taggedSegment{a: a, b: b, index: -1}
		s.output = append(s.output, seg)
		for _, old := range l.input[i:j] {
			old.gone = true
		}
		l.result = append(l.result, seg)
		return
	}
	s.section(l, i, far, depth)
	s.section(l, far, j, depth)
}

func (s *simplifier) endpoint(l *taggedLine) {
	if l.size() <= l.minimum {
		return
	}
	first, last := l.result[0], l.result[len(l.result)-1]
	a, b, end := last.a, first.b, first.a
	if segmentDistance(end, a, b) > s.tolerance {
		return
	}
	if orient(a, b, end) != 0 {
		section := []Point{last.a, first.a, first.b}
		if s.crossesOutput(a, b) || s.crossesInput(a, b, nil, 0, 0) || s.jumps(l, a, b, section) {
			return
		}
	}
	for _, seg := range l.input {
		if seg.a == first.a && seg.b == first.b || seg.a == last.a && seg.b == last.b {
			seg.gone = true
		}
	}
	for _, seg := range []*taggedSegment{first, last} {
		if i := slices.Index(s.output, seg); i >= 0 {
			s.output = slices.Delete(s.output, i, i+1)
		}
	}
	first.a = last.a
	l.result = l.result[:len(l.result)-1]
	s.output = append(s.output, first)
}

func invalidIntersection(a, b, c, d Point) bool {
	if a == c && b == d || a == d && b == c {
		return true
	}
	if !BoundsOf(a, b).Intersects(BoundsOf(c, d)) {
		return false
	}
	if properCrossing(a, b, c, d) {
		return true
	}
	inner := func(p, x, y Point) bool { return p != x && p != y && onSegment(p, x, y) }
	return inner(a, c, d) || inner(b, c, d) || inner(c, a, b) || inner(d, a, b)
}

func (s *simplifier) crossesOutput(a, b Point) bool {
	return slices.ContainsFunc(s.output, func(o *taggedSegment) bool { return invalidIntersection(o.a, o.b, a, b) })
}

func (s *simplifier) crossesInput(a, b Point, own *taggedLine, from, to int) bool {
	for _, l := range s.lines {
		for _, seg := range l.input {
			if !seg.gone && invalidIntersection(seg.a, seg.b, a, b) &&
				!(own != nil && l == own && seg.index >= from && seg.index < to) {
				return true
			}
		}
	}
	return false
}

func (s *simplifier) jumps(line *taggedLine, a, b Point, section []Point) bool {
	box := BoundsOf(section...)
	for _, other := range s.lines {
		if other == line || len(other.points) < 2 {
			continue
		}
		p := other.points[1]
		if len(other.result) > 0 {
			p = other.result[0].a
		}
		if !box.Has(p) {
			continue
		}
		var before int
		for i := 0; i+1 < len(section); i++ {
			before += crossings(p, section[i], section[i+1])
		}
		if before%2 != crossings(p, a, b)%2 {
			return true
		}
	}
	return false
}

func crossings(p, a, b Point) int {
	if a[0] < p[0] && b[0] < p[0] {
		return 0
	}
	if a[1] > p[1] && b[1] <= p[1] || b[1] > p[1] && a[1] <= p[1] {
		side := orient(a, b, p)
		if b[1] < a[1] {
			side = -side
		}
		if side > 0 {
			return 1
		}
	}
	return 0
}

func (m Multi) Simplify(tolerance float64) Multi {
	var lines [][]Point
	for _, p := range m {
		for _, r := range p {
			lines = append(lines, r)
		}
	}
	rings := make([]bool, len(lines))
	for i := range rings {
		rings[i] = true
	}
	lines = simplifyLines(lines, rings, tolerance)
	var result Multi
	at := 0
	for _, p := range m {
		var polygon Polygon
		for range p {
			polygon = append(polygon, lines[at])
			at++
		}
		result = append(result, polygon)
	}
	return result
}

func SimplifyLine(line []Point, tolerance float64) []Point {
	return simplifyLines([][]Point{line}, []bool{false}, tolerance)[0]
}
