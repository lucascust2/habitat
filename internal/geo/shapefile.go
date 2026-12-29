package geo

import "slices"

func FromShapefile(rings [][][2]float64) Multi {
	var shells, holes []Ring
	for _, r := range rings {
		if signedArea(r) > 0 {
			holes = append(holes, r)
		} else {
			shells = append(shells, r)
		}
	}
	if len(shells) == 0 {
		shells, holes = holes, nil
	}
	result := make(Multi, len(shells))
	for i, s := range shells {
		result[i] = Polygon{s}
	}
	for _, hole := range holes {
		i := 0
		if len(shells) > 1 {
			i = slices.IndexFunc(shells, func(s Ring) bool { return contains(s, hole) })
		}
		if i < 0 {
			result = append(result, Polygon{hole})
			continue
		}
		result[i] = append(result[i], hole)
	}
	return result
}
