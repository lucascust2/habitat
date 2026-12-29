package geo

import (
	"container/heap"
	"math"
	"slices"
)

func (m Multi) InteriorPoint() Point {
	var best Point
	width := -1.0
	for _, p := range m {
		box := Multi{p}.Bounds()
		centre := (box.MinY + box.MaxY) / 2
		low, high := box.MinY, box.MaxY
		for _, r := range p {
			for _, q := range r {
				if y := q[1]; y <= centre {
					low = max(low, y)
				} else {
					high = min(high, y)
				}
			}
		}
		y := (high + low) / 2
		var crossings []float64
		for _, r := range p {
			for i := 1; i < len(r); i++ {
				a, b := r[i-1], r[i]
				if a[1] > y && b[1] > y || a[1] < y && b[1] < y || a[1] == b[1] ||
					a[1] == y && b[1] < y || b[1] == y && a[1] < y {
					continue
				}
				x := a[0]
				if a[0] != b[0] {
					slope := (b[1] - a[1]) / (b[0] - a[0])
					x = a[0] + (y-a[1])/slope
				}
				crossings = append(crossings, x)
			}
		}
		slices.Sort(crossings)
		point, section := p[0][0], 0.0
		for i := 0; i+1 < len(crossings); i += 2 {
			if w := crossings[i+1] - crossings[i]; w > section {
				section, point = w, Point{(crossings[i] + crossings[i+1]) / 2, y}
			}
		}
		if section > width {
			width, best = section, point
		}
	}
	return best
}

type cell struct{ x, y, half, distance, limit float64 }

type cells []cell

func (c cells) Len() int           { return len(c) }
func (c cells) Less(i, j int) bool { return c[i].limit > c[j].limit }
func (c cells) Swap(i, j int)      { c[i], c[j] = c[j], c[i] }
func (c *cells) Push(x any)        { *c = append(*c, x.(cell)) }
func (c *cells) Pop() any {
	old := *c
	x := old[len(old)-1]
	*c = old[:len(old)-1]
	return x
}

func (p Polygon) PoleOfInaccessibility(tolerance float64) Point {
	m := Multi{p}
	signed := func(x, y float64) float64 {
		q := Point{x, y}
		distance := math.Inf(1)
		for _, r := range p {
			for i := 1; i < len(r); i++ {
				distance = min(distance, segmentDistance(q, r[i-1], r[i]))
			}
		}
		if m.Location(q) < 0 {
			return -distance
		}
		return distance
	}
	make := func(x, y, half float64) cell {
		d := signed(x, y)
		return cell{x, y, half, d, d + float64(half*1.4142135623730951)}
	}
	box := m.Bounds()
	queue := &cells{}
	if size := max(box.MaxX-box.MinX, box.MaxY-box.MinY); size != 0 {
		heap.Push(queue, make((box.MinX+box.MaxX)/2, (box.MinY+box.MaxY)/2, size/2))
	}
	start := m.InteriorPoint()
	best := make(start[0], start[1], 0)
	dx, dy := box.MaxX-box.MinX, box.MaxY-box.MinY
	factor := max(int(math.Log(math.Sqrt(float64(dx*dx)+float64(dy*dy))/tolerance)), 1)
	for n := 0; queue.Len() > 0 && n < 2000+2000*factor; n++ {
		c := heap.Pop(queue).(cell)
		if c.limit < best.distance {
			break
		}
		if c.distance > best.distance {
			best = c
		}
		if c.limit-best.distance > tolerance {
			h := c.half / 2
			for _, offset := range [4]Point{{-h, -h}, {h, -h}, {-h, h}, {h, h}} {
				heap.Push(queue, make(c.x+offset[0], c.y+offset[1], h))
			}
		}
	}
	return Point{best.x, best.y}
}
