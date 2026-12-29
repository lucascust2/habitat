package city

import (
	"cmp"
	"slices"
)

// vector4 is east, north, scaled log floor area and scaled construction year.
type vector4 = [4]float64

type kdTree struct {
	points []vector4
	order  []int32
	splits []float64 // splitting value of the node whose right half starts here
}

const leaf = 12

func newKDTree(points []vector4) *kdTree {
	t := &kdTree{points: points, order: make([]int32, len(points)), splits: make([]float64, len(points))}
	for i := range t.order {
		t.order[i] = int32(i)
	}
	t.build(0, len(points), 0)
	return t
}

func (t *kdTree) build(low, high, axis int) {
	if high-low <= leaf {
		return
	}
	slices.SortFunc(t.order[low:high], func(a, b int32) int {
		return cmp.Or(cmp.Compare(t.points[a][axis], t.points[b][axis]), cmp.Compare(a, b))
	})
	mid := (low + high) / 2
	t.splits[mid] = t.points[t.order[mid]][axis]
	t.build(low, mid, (axis+1)%4)
	t.build(mid, high, (axis+1)%4)
}

type neighbor struct {
	distance float64
	index    int32
}

func nearer(a, b neighbor) bool {
	return a.distance < b.distance || a.distance == b.distance && a.index < b.index
}

func (t *kdTree) nearest(q vector4, k int, found []neighbor) []neighbor {
	found = found[:0]
	var visit func(low, high, axis int)
	visit = func(low, high, axis int) {
		if high-low <= leaf {
			for _, i := range t.order[low:high] {
				p := t.points[i]
				dx, dy, dz, dw := p[0]-q[0], p[1]-q[1], p[2]-q[2], p[3]-q[3]
				n := neighbor{float64(dx*dx) + float64(dy*dy) + float64(dz*dz) + float64(dw*dw), i}
				if len(found) == k {
					if !nearer(n, found[k-1]) {
						continue
					}
					found = found[:k-1]
				}
				at := len(found)
				found = append(found, n)
				for at > 0 && nearer(n, found[at-1]) {
					found[at] = found[at-1]
					at--
				}
				found[at] = n
			}
			return
		}
		mid := (low + high) / 2
		split := t.splits[mid]
		near, far := [2]int{low, mid}, [2]int{mid, high}
		if q[axis] >= split {
			near, far = far, near
		}
		visit(near[0], near[1], (axis+1)%4)
		if d := q[axis] - split; len(found) < k || float64(d*d) <= found[len(found)-1].distance {
			visit(far[0], far[1], (axis+1)%4)
		}
	}
	visit(0, len(t.points), 0)
	return found
}
