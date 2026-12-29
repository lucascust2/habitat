package geo

type Index struct {
	shapes []Multi
	grid   *grid
}

func NewIndex(shapes []Multi) *Index {
	boxes := make([]Box, len(shapes))
	for i, s := range shapes {
		boxes[i] = s.Bounds()
	}
	return &Index{shapes: shapes, grid: newGrid(boxes)}
}

func (x *Index) Containing(p Point) []int {
	var found []int
	for _, i := range x.grid.query(Box{p[0], p[1], p[0], p[1]}) {
		if x.shapes[i].Location(p) > 0 {
			found = append(found, int(i))
		}
	}
	return found
}
